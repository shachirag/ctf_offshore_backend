package catches

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"
	"fmt"
	"path/filepath"
	"strconv"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func EditCatch(ctx context.Context, db *database.DB, catchId string, input model.EditCatchRequestInput) (*model.Response, error) {
	var (
		catchColl = db.GetCollection("catch")
	)

	catchObjID, err := primitive.ObjectIDFromHex(catchId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid catch Id")
	}

	longitude, err := strconv.ParseFloat(input.Longitude, 64)
	if err != nil {
		return nil, gqlerror.Errorf("invalid longitude format")
	}

	latitude, err := strconv.ParseFloat(input.Latitude, 64)
	if err != nil {
		return nil, gqlerror.Errorf("invalid latitude format")
	}

	newPhotosURLs := make([]string, 0)
	if input.NewPhotosFiles != nil {
		imagesFiles := input.NewPhotosFiles
		for _, upload := range imagesFiles {
			fileHeader := upload.Filename
			fileExtension := filepath.Ext(fileHeader)
			id := primitive.NewObjectID()
			fileName := fmt.Sprintf("catch/%v-images%v", id.Hex(), fileExtension)
			imageURL, err := utils.UploadToS3(fileName, upload.File)
			if err != nil {
				return nil, gqlerror.Errorf("Failed to upload photos")
			}
			newPhotosURLs = append(newPhotosURLs, imageURL)
		}
	}

	filter := bson.M{"_id": catchObjID}

	updateFields := bson.M{
		"location.address":     input.Location,
		"location.type":        "Point",
		"location.coordinates": []float64{longitude, latitude},
		"tagNumber":            input.TagNumber,
		"story":                input.Story,
		"pricePerLbs":          input.PricePerLbs,
		"totalWeight":          input.TotalWeight,
		"totalPrice":           input.TotalPrice,
		"updatedAt":            time.Now().UTC(),
	}

	updateFields["images"] = append(input.OldPhotosUrls, newPhotosURLs...)
	update := bson.M{"$set": updateFields}

	updateRes, err := catchColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to update catch" + err.Error())
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("No catch found")
	}

	return &model.Response{
		Message: "Catch Updated Successfully",
	}, nil
}
