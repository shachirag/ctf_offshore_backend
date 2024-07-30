package catches

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func CatchChangeStatus(ctx context.Context, db *database.DB, sellerId string, status string) (*model.Response, error) {
	var (
		catchColl = db.GetCollection("catch")
		catch     entity.CatchEntity
	)

	adminData, err := utils.ExtractAdminFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	catchObjId, err := primitive.ObjectIDFromHex(sellerId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid catch Id")
	}

	filter := bson.M{"_id": catchObjId}

	err = db.GetCollection("catch").FindOne(ctx, filter).Decode(&catch)
	if err != nil {
		return nil, gqlerror.Errorf("Internal server error while fetching the catch.")
	}

	update := bson.M{
		"$set": bson.M{
			"status":          status,
			"approvedBy.id":   adminData.Id,
			"approvedBy.type": adminData.Role,
			"updatedAt":       time.Now().UTC(),
		},
	}

	session, err := db.GetMongoClient().StartSession()
	if err != nil {
		return nil, gqlerror.Errorf("Failed to start session")
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

		updateRes, err := catchColl.UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to update catch status")
		}

		if updateRes.MatchedCount == 0 {
			return nil, gqlerror.Errorf("No catch found")
		}

		fishFilter := bson.M{
			"_id": catch.Species.ID,
		}

		var fish entity.FishInventoryEntity
		err = db.GetCollection("fishInventory").FindOne(ctx, fishFilter).Decode(&fish)
		if err != nil {
			return nil, gqlerror.Errorf("Internal server error while fetching the fish.")
		}

		fishUpdate := bson.M{
			"$set": bson.M{
				"quantityInStock": fish.QuantityInStock + catch.TotalWeight,
			},
		}

		_, err = db.GetCollection("fishInventory").UpdateOne(sessCtx, fishFilter, fishUpdate)
		if err != nil {
			return nil, gqlerror.Errorf("Internal server error while fetching the fish.")
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return nil, gqlerror.Errorf("Transaction failed: %v", err)
	}

	return &model.Response{
		Message: "Status Updated Successfully",
	}, nil
}
