package catches

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"
	"fmt"
	"path/filepath"
	"strconv"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func EditCatch(ctx context.Context, db *database.DB, catchId string, input model.EditCatchRequestInput) (*model.Response, error) {
	var (
		catchColl = db.GetCollection("catch")
	)

	catchObjID, err := primitive.ObjectIDFromHex(catchId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid catch Id")
	}

	filter := bson.M{"_id": catchObjID}
	var catch entity.CatchEntity
	err = catchColl.FindOne(ctx, bson.M{"_id": catchObjID}).Decode(&catch)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("catch not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch catch")
	}

	if input.TagNumber != catch.TagNumber {
		existingTagNumberFilter := bson.M{"tagNumber": input.TagNumber}
		var existingCatch entity.CatchEntity
		err = catchColl.FindOne(ctx, existingTagNumberFilter).Decode(&existingCatch)
		if err == nil {
			return nil, gqlerror.Errorf("The tag number '%s' is already in use. Please use a different tag number.", input.TagNumber)
		}
		if err != mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("Failed to check existing TagNumber")
		}
	}

	fishObjID, err := primitive.ObjectIDFromHex(input.SpeciesID)
	if err != nil {
		return nil, gqlerror.Errorf("invalid fishInventory Id")
	}

	var fishInventory entity.FishInventoryEntity
	err = db.GetCollection("fishInventory").FindOne(ctx, bson.M{"_id": fishObjID}).Decode(&fishInventory)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch fishInventory")
	}

	if catch.Status == "approved" {
		return nil, gqlerror.Errorf("This catch has already been approved and cannot be edited.")
	} else if catch.Status == "rejected" {
		return nil, gqlerror.Errorf("This catch has already been rejected and cannot be edited.")
	}

	dateTime, err := utils.ParseDate(input.DateTime)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to covert date")
	}

	dateTimeUtc := dateTime.UTC()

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

	updateFields := bson.M{
		"location.address":                 input.Location,
		"location.type":                    "Point",
		"location.coordinates":             []float64{longitude, latitude},
		"tagNumber":                        input.TagNumber,
		"story":                            input.Story,
		"species.id":                       fishObjID,
		"species.name":                     fishInventory.SpeciesName,
		"sellerPricePerLbs":                input.PricePerLbs,
		"consumerPricePerLbs":              input.PricePerLbs,
		"totalWeight":                      input.TotalWeight,
		"dateTime":                         dateTimeUtc,
		"buyerTotalPrice":                  fishInventory.BuyerPrice * input.TotalWeight,
		"consumerTotalPrice":               fishInventory.ConsumerPrice * input.TotalWeight,
		"sellerTotalPrice":                 input.TotalPrice,
		"updatedAt":                        time.Now().UTC(),
		"sellerCatch.location.address":     input.Location,
		"sellerCatch.location.type":        "Point",
		"sellerCatch.location.coordinates": []float64{longitude, latitude},
		"sellerCatch.tagNumber":            input.TagNumber,
		"sellerCatch.story":                input.Story,
		"sellerCatch.species.id":           fishObjID,
		"sellerCatch.species.name":         fishInventory.SpeciesName,
		"sellerCatch.sellerPricePerLbs":    input.PricePerLbs,
		"sellerCatch.totalWeight":          input.TotalWeight,
		"sellerCatch.dateTime":             dateTimeUtc,
		"sellerCatch.buyerTotalPrice":      fishInventory.BuyerPrice * input.TotalWeight,
		"sellerCatch.buyerPricePerLbs":     catch.BuyerPricePerLbs,
		"sellerCatch.sellerTotalPrice":     input.TotalPrice,
		"sellerCatch.consumerPricePerLbs":  catch.ConsumerPricePerLbs,
		"sellerCatch.consumerTotalPrice":   fishInventory.ConsumerPrice * input.TotalWeight,
		"sellerCatch.updatedAt":            time.Now().UTC(),
	}

	updateFields["images"] = append(input.OldPhotosUrls, newPhotosURLs...)
	updateFields["sellerCatch.images"] = append(input.OldPhotosUrls, newPhotosURLs...)
	update := bson.M{"$set": updateFields}

	session, err := db.GetMongoClient().StartSession()
	if err != nil {
		return nil, gqlerror.Errorf("Failed to start session")
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

		updateRes, err := catchColl.UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to update catch" + err.Error())
		}

		if updateRes.MatchedCount == 0 {
			return nil, gqlerror.Errorf("No catch found")
		}

		trackInfoFilter := bson.M{
			"tagNumber": input.TagNumber,
		}

		trackInfoUpdate := bson.M{
			"$set": bson.M{
				"tagNumber": input.TagNumber,
			},
		}

		_, err = db.GetCollection("trackInfo").UpdateOne(sessCtx, trackInfoFilter, trackInfoUpdate)
		if err != nil && err != mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("Failed to update trackInfo")
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return nil, gqlerror.Errorf("Transaction failed: %v", err)
	}

	return &model.Response{
		Message: "Catch Updated Successfully",
	}, nil
}
