package fishinventory

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func HideUnhideFishInventoryData(ctx context.Context, db *database.DB, fishId string, status bool) (*model.Response, error) {

	fishObjID, err := primitive.ObjectIDFromHex(fishId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid fishInventory Id")
	}

	filter := bson.M{
		"_id": fishObjID,
	}

	update := bson.M{
		"$set": bson.M{
			"isHide": status,
		},
	}

	updateRes, err := db.GetCollection("fishInventory").UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to hide fishInventory")
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("No fishInventory found")
	}

	return &model.Response{
		Message: "FishInventory Hide Successfully",
	}, nil
}
