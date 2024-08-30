package fishinventory

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func GetAllFishInventories(ctx context.Context, db *database.DB) ([]*model.FishInventories, error) {
	var (
		fishInventoryColl = db.GetCollection("fishInventory")
	)

	filter := bson.M{}

	sortOptions := options.Find().SetSort(bson.M{"speciesName": 1})

	cursor, err := fishInventoryColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch fishInventory")
	}
	defer cursor.Close(ctx)

	var fishInventoryData []*model.FishInventories
	for cursor.Next(ctx) {
		var fishInventory entity.FishInventoryEntity
		if err := cursor.Decode(&fishInventory); err != nil {
			return nil, gqlerror.Errorf("Failed to deocde categories")
		}

		fishInventoryData = append(fishInventoryData, &model.FishInventories{
			ID:              fishInventory.Id.Hex(),
			SpeciesName:     fishInventory.SpeciesName,
			SellerPrice:     fishInventory.SellerPrice,
			BuyerPrice:      fishInventory.BuyerPrice,
			ConsumerPrice:   fishInventory.ConsumerPrice,
			Image:           fishInventory.Image,
			QuantityInStock: fishInventory.QuantityInStock,
			IsHide:          fishInventory.IsHide,
		})

	}

	if len(fishInventoryData) == 0 {
		return []*model.FishInventories{}, nil
	}

	return fishInventoryData, nil

}
