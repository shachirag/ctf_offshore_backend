package fish

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func GetBuyerFishCatches(ctx context.Context, db *database.DB, fishId string) ([]*model.BuyerCatchesByFish, error) {
	var (
		catchColl = db.GetCollection("catch")
	)

	fishObjId, err := primitive.ObjectIDFromHex(fishId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid fish Id")
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	filter := bson.M{
		"status":     "approved",
		"species.id": fishObjId,
		"isDeleted":  false,
		"orderId":    bson.M{"$exists": false},
	}

	cursor, err := catchColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch catch")
	}
	defer cursor.Close(ctx)

	var fishInventoryData []*model.BuyerCatchesByFish
	for cursor.Next(ctx) {
		var catch entity.CatchEntity
		if err := cursor.Decode(&catch); err != nil {
			return nil, gqlerror.Errorf("Failed to decode catch")
		}

		image := ""
		if len(catch.Images) > 0 {
			image = catch.Images[0]
		}

		fishInventoryData = append(fishInventoryData, &model.BuyerCatchesByFish{
			ID:     catch.Id.Hex(),
			Weight: catch.TotalWeight,
			Image:  image,
			Price:  catch.BuyerTotalPrice,
		})
	}

	return fishInventoryData, nil
}
