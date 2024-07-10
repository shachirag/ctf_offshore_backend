package delieveryboy

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"encoding/json"
	"fmt"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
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
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("No Fish Found")
		}
	}

	catchJSON, err := json.MarshalIndent(catch, "", "  ")
	if err != nil {
		return nil, gqlerror.Errorf("Failed to encode catch entity to JSON")
	}
	fmt.Println(string(catchJSON))

	fmt.Println("33", catch.TotalPrice)
	fmt.Println("34", catch.TotalWeight)
	fmt.Println("3", catch.Status)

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
		Location:    catch.Location,
		Story:       catch.Story,
		Images:      images,
	}, nil
}
