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

	filter := bson.M{
		"tagNumber": tagNumber,
		"status":    "approved",
	}

	err := catchColl.FindOne(ctx, filter).Decode(&catch)
	if err != nil {
		return &model.Fish{
			Status: false,
		}, nil
	}

	// catchJSON, err := json.MarshalIndent(catch, "", "  ")
	// if err != nil {
	// 	return nil, gqlerror.Errorf("Failed to encode catch entity to JSON")
	// }

	images := []string{}
	if len(catch.Images) > 0 {
		images = catch.Images
	}

	return &model.Fish{
		ID:          catch.Id.Hex(),
		TotalWeight: catch.TotalWeight,
		TotalPrice:  catch.TotalPrice,
		TagNumber:   catch.TagNumber,
		DateTime:    catch.DateTime.Format(time.DateOnly),
		Location:    catch.Location.Address,
		Story:       catch.Story,
		Images:      images,
		Status:      true,
	}, nil
}
