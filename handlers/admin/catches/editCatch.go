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

func EditAdminSideCatch(ctx context.Context, db *database.DB, catchId string, input model.EditAdminSideCatchRequestInput) (*model.Response, error) {
	var (
		catchColl = db.GetCollection("catch")
	)

	adminData, err := utils.ExtractAdminFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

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

	if catch.Status == "pending" {
		return nil, gqlerror.Errorf("You cannot edit this catch. Please approve it first before making any edits.")
	} else if catch.Status == "rejected" {
		return nil, gqlerror.Errorf("You cannot edit this catch as it has already been rejected")
	}

	var fishInventoryOldData entity.FishInventoryEntity
	err = db.GetCollection("fishInventory").FindOne(ctx, bson.M{"_id": catch.Species.ID}).Decode(&fishInventoryOldData)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch fishInventory")
	}

	fishObjID, err := primitive.ObjectIDFromHex(input.SpeciesID)
	if err != nil {
		return nil, gqlerror.Errorf("invalid fishInventory Id")
	}

	var fishInventoryNewData entity.FishInventoryEntity
	err = db.GetCollection("fishInventory").FindOne(ctx, bson.M{"_id": fishObjID}).Decode(&fishInventoryNewData)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch fishInventory")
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

	updateFields := bson.M{
		"location.address":                input.Location,
		"location.type":                   "Point",
		"location.coordinates":            []float64{longitude, latitude},
		"tagNumber":                       input.TagNumber,
		"story":                           input.Story,
		"species.id":                      fishInventoryNewData.Id,
		"species.name":                    fishInventoryNewData.SpeciesName,
		"pricePerLbs":                     catch.PricePerLbs,
		"totalPrice":                      catch.PricePerLbs * input.TotalWeight,
		"buyerTotalPrice":                 catch.BuyerPricePerLbs * input.TotalWeight,
		"totalWeight":                     input.TotalWeight,
		"updatedAt":                       time.Now().UTC(),
		"adminCatch.editBy.id":            adminData.Id,
		"adminCatch.editBy.type":          adminData.Role,
		"adminCatch.address":              input.Location,
		"adminCatch.location.type":        "Point",
		"adminCatch.location.coordinates": []float64{longitude, latitude},
		"adminCatch.tagNumber":            input.TagNumber,
		"adminCatch.story":                input.Story,
		"adminCatch.species.id":           fishInventoryNewData.Id,
		"adminCatch.species.name":         fishInventoryNewData.SpeciesName,
		"adminCatch.pricePerLbs":          catch.PricePerLbs,
		"adminCatch.totalPrice":           catch.PricePerLbs * input.TotalWeight,
		"adminCatch.buyerTotalPrice":      catch.BuyerPricePerLbs * input.TotalWeight,
		"adminCatch.totalWeight":          input.TotalWeight,
		"adminCatch.updatedAt":            time.Now().UTC(),
	}

	updateFields["images"] = append(input.OldPhotosUrls, newPhotosURLs...)
	update := bson.M{"$set": updateFields}

	session, err := db.GetMongoClient().StartSession()
	if err != nil {
		return nil, gqlerror.Errorf("Failed to start session")
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

		updateRes, err := catchColl.UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to update catch")
		}

		if updateRes.MatchedCount == 0 {
			return nil, gqlerror.Errorf("No catch found")
		}

		fishInventoryFilter := bson.M{
			"_id": catch.Species.ID,
		}

		oldWeight := catch.TotalWeight
		adjustedStock := fishInventoryOldData.QuantityInStock - oldWeight

		fishInventoryUpdate := bson.M{
			"$set": bson.M{
				"quantityInStock": adjustedStock,
			},
		}

		_, err = db.GetCollection("fishInventory").UpdateOne(sessCtx, fishInventoryFilter, fishInventoryUpdate)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to update stock of fish inventory")
		}

		newWeight := input.TotalWeight
		adjustedNewStock := fishInventoryNewData.QuantityInStock + newWeight

		fishInventoryNewUpdate := bson.M{
			"$set": bson.M{
				"quantityInStock": adjustedNewStock,
			},
		}

		fishInventoryNewFilter := bson.M{
			"_id": fishObjID,
		}

		_, err = db.GetCollection("fishInventory").UpdateOne(sessCtx, fishInventoryNewFilter, fishInventoryNewUpdate)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to update stock of fish inventory")
		}

		trackInfoFilter := bson.M{
			"tagNumber": catch.TagNumber,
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
