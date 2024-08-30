package fishinventory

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

func GetCategoryData(ctx context.Context, db *database.DB, categoryId string) (*model.FishInventory, error) {
	var fishInventory entity.FishInventoryEntity

	fishInventoryObjID, err := primitive.ObjectIDFromHex(categoryId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid fishInventory Id")
	}

	fishInventoryColl := db.GetCollection("fishInventory")

	err = fishInventoryColl.FindOne(ctx, bson.M{"_id": fishInventoryObjID}).Decode(&fishInventory)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("fishInventory not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch fishInventory")
	}

	return &model.FishInventory{
		ID:            fishInventory.Id.Hex(),
		SpeciesName:   fishInventory.SpeciesName,
		SellerPrice:   fishInventory.SellerPrice,
		BuyerPrice:    fishInventory.BuyerPrice,
		ConsumerPrice: fishInventory.ConsumerPrice,
		Image:         fishInventory.Image,
		IsHide:        fishInventory.IsHide,
	}, nil
}
