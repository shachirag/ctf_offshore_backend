package catches

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func AdminDeleteCatch(ctx context.Context, db *database.DB, catchId string) (*model.Response, error) {

	catchObjID, err := primitive.ObjectIDFromHex(catchId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid catch Id")
	}

	filter := bson.M{
		"_id": catchObjID,
	}

	var catch entity.CatchEntity
	err = db.GetCollection("catch").FindOne(ctx, bson.M{"_id": catchObjID}).Decode(&catch)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("catch not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch catch")
	}

	var fishInventory entity.FishInventoryEntity
	err = db.GetCollection("fishInventory").FindOne(ctx, bson.M{"_id": catch.Species.ID}).Decode(&fishInventory)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch fishInventory")
	}

	update := bson.M{
		"$set": bson.M{
			"isDeleted":            true,
			"adminCatch.isDeleted": true,
		},
	}

	session, err := db.GetMongoClient().StartSession()
	if err != nil {
		return nil, gqlerror.Errorf("Failed to start session")
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

		updateRes, err := db.GetCollection("catch").UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to delete catch")
		}

		if updateRes.MatchedCount == 0 {
			return nil, gqlerror.Errorf("No catch found")
		}

		fishInventoryFilter := bson.M{
			"_id": catch.Species.ID,
		}

		fishInventoryUpdate := bson.M{
			"$set": bson.M{
				"quantityInStock": fishInventory.QuantityInStock - catch.TotalWeight,
			},
		}

		_, err = db.GetCollection("fishInventory").UpdateOne(sessCtx, fishInventoryFilter, fishInventoryUpdate)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to update stock of fish inventory")
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return nil, gqlerror.Errorf("Transaction failed: %v", err)
	}

	return &model.Response{
		Message: "Catch Deleted Successfully",
	}, nil
}
