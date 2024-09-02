package delieveryboy

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetFishDetailbyTagNumber(ctx context.Context, db *database.DB, tagNumber string) (*model.Fish, error) {
	var catch entity.CatchEntity

	catchColl := db.GetCollection("catch")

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

	images := []string{}
	if len(catch.Images) > 0 {
		images = catch.Images
	}

	var trackInfo entity.TrackInfoEntity
	trackInfoFilter := bson.M{
		"tagNumber":      tagNumber,
		"deliveryStatus": bson.M{"$exists": true},
	}

	err = db.GetCollection("trackInfo").FindOne(ctx, trackInfoFilter).Decode(&trackInfo)
	if err != nil && err != mongo.ErrNoDocuments {
		return &model.Fish{
			Status: false,
		}, nil
	}

	var deliveryStatus string
	var deliveryDateTime string
	if trackInfo.DeliveryStatus != nil {
		deliveryStatus = trackInfo.DeliveryStatus.Status
		deliveryDateTime = trackInfo.DeliveryStatus.DeliveryDateTime.Format(time.RFC3339)
	}

	return &model.Fish{
		ID:              catch.Id.Hex(),
		TotalWeight:     catch.TotalWeight,
		TotalPrice:      catch.BuyerPricePerLbs * catch.TotalWeight,
		PricePerLbs:     catch.BuyerPricePerLbs,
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
			Status:           deliveryStatus,
			DeliveryDateTime: deliveryDateTime,
		},
	}, nil
}
