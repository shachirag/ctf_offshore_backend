package catches

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
)

func EditAdminSideBuyerPrice(ctx context.Context, db *database.DB) (*model.Response, error) {
	var (
		catchColl         = db.GetCollection("catch")
		fishInventoryColl = db.GetCollection("fishInventory")
	)

	catchesCursor, err := catchColl.Find(ctx, bson.M{})
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch catches")
	}
	defer catchesCursor.Close(ctx)

	var catches []entity.CatchEntity
	if err := catchesCursor.All(ctx, &catches); err != nil {
		return nil, gqlerror.Errorf("Failed to decode catches")
	}

	for _, catch := range catches {
		fishInventoryObjID := catch.Species.ID
		var fishInventory model.FishInventory
		err := fishInventoryColl.FindOne(ctx, bson.M{"_id": fishInventoryObjID}).Decode(&fishInventory)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to fetch fish inventory details for catch ID ")
		}

		buyerTotalPrice := catch.TotalWeight * fishInventory.BuyerPrice

		filter := bson.M{"_id": catch.Id}
		update := bson.M{
			"$set": bson.M{
				"buyerTotalPrice":  buyerTotalPrice,
				"buyerPricePerLbs": fishInventory.BuyerPrice,
				"updatedAt":        time.Now().UTC(),
			},
		}

		_, err = catchColl.UpdateOne(ctx, filter, update)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to update catch ID ")
		}
	}

	return &model.Response{
		Message: "Catches Updated Successfully",
	}, nil
}
