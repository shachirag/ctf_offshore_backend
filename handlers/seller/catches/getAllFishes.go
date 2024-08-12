package catches

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func GetFishes(ctx context.Context, db *database.DB) ([]*model.Fishes, error) {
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

	var fishInventoryData []*model.Fishes
	for cursor.Next(ctx) {
		var fishInventory entity.FishInventoryEntity
		if err := cursor.Decode(&fishInventory); err != nil {
			return nil, gqlerror.Errorf("Failed to deocde categories")
		}

		fishInventoryData = append(fishInventoryData, &model.Fishes{
			ID:          fishInventory.Id.Hex(),
			Name:        fishInventory.SpeciesName,
			PricePerLbs: fishInventory.SellerPrice,
		})
	}

	if len(fishInventoryData) == 0 {
		return []*model.Fishes{}, nil
	}

	return fishInventoryData, nil

}
