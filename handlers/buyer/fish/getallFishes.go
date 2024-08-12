package fish

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func GetBuyerFishInventories(ctx context.Context, db *database.DB) ([]*model.BuyerFishInventories, error) {
	var (
		fishInventoryColl = db.GetCollection("fishInventory")
	)

	filter := bson.M{
		"isDeleted": false,
	}

	sortOptions := options.Find().SetSort(bson.M{"speciesName": 1})

	cursor, err := fishInventoryColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch fishInventory")
	}
	defer cursor.Close(ctx)

	var fishInventoryData []*model.BuyerFishInventories
	for cursor.Next(ctx) {
		var fishInventory entity.FishInventoryEntity
		if err := cursor.Decode(&fishInventory); err != nil {
			return nil, gqlerror.Errorf("Failed to deocde fishInventory")
		}

		fishInventoryData = append(fishInventoryData, &model.BuyerFishInventories{
			ID:              fishInventory.Id.Hex(),
			SpeciesName:     fishInventory.SpeciesName,
			BuyerPrice:      fishInventory.BuyerPrice,
			Image:           fishInventory.Image,
			QuantityInStock: fishInventory.QuantityInStock,
		})

	}

	if len(fishInventoryData) == 0 {
		return []*model.BuyerFishInventories{}, nil
	}

	return fishInventoryData, nil

}
