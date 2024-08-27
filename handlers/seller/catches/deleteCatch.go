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

func DeleteCatch(ctx context.Context, db *database.DB, catchId string) (*model.Response, error) {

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

	if catch.Status == "approved" {
		return nil, gqlerror.Errorf("This catch has already been approved and cannot be deleted.")
	} else if catch.Status == "rejected" {
		return nil, gqlerror.Errorf("This catch has already been rejected and cannot be deleted.")
	}

	update := bson.M{
		"$set": bson.M{
			"isDeleted":             true,
			"sellerCatch.isDeleted": true,
		},
	}

	updateRes, err := db.GetCollection("catch").UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to delete catch")
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("No catch found")
	}

	return &model.Response{
		Message: "Catch Deleted Successfully",
	}, nil
}
