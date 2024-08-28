package delieveryboy

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

func GetFishDetailbyTagNumber(ctx context.Context, db *database.DB, tagNumber string) (*model.Fish, error) {
	var catch entity.CatchEntity

	catchColl := db.GetCollection("catch")
	fishInventoryColl := db.GetCollection("fishInventory")

	filter := bson.M{
		"tagNumber": tagNumber,
		"status":    "approved",
		"isDeleted": false,
	}

	err := catchColl.FindOne(ctx, filter).Decode(&catch)
	if err != nil {
		return &model.Fish{
			Status: false,
		}, nil
	}

	fishInventoryFilter := bson.M{
		"_id": catch.Species.ID,
	}

	var fishInventory entity.FishInventoryEntity
	err = fishInventoryColl.FindOne(ctx, fishInventoryFilter).Decode(&fishInventory)
	if err != nil {
		return &model.Fish{
			Status: false,
		}, nil
	}

	images := []string{}
	if len(catch.Images) > 0 {
		images = catch.Images
	}

	var orderStatus string
	var orderDeliveryStartTime string
	var orderDeliveryEndTime string
	if catch.DeliveryStatus != nil {
		orderStatus = catch.DeliveryStatus.Status
		orderDeliveryStartTime = catch.DeliveryStatus.DeliveryStartTime.Format(time.RFC3339)
		orderDeliveryEndTime = catch.DeliveryStatus.DeliveryEndTime.Format(time.RFC3339)
	}

	return &model.Fish{
		ID:              catch.Id.Hex(),
		TotalWeight:     catch.TotalWeight,
		TotalPrice:      fishInventory.BuyerPrice,
		TagNumber:       catch.TagNumber,
		FishSpeciesName: catch.Species.Name,
		DateTime:        catch.DateTime.Format("01/02/2006"),
		Location:        catch.Location.Address,
		Story:           catch.Story,
		Latitude:        catch.Location.Coordinates[1],
		Longitude:       catch.Location.Coordinates[0],
		Images:          images,
		Status:          true,
		DeliveryStatus: &model.DeliveryStatus{
			Status:            orderStatus,
			DeliveryStartTime: orderDeliveryStartTime,
			DeliveryEndTime:   orderDeliveryEndTime,
		},
	}, nil
}
