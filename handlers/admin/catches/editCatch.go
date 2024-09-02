package catches

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"
	"fmt"
	"path/filepath"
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

	var fishInventoryData entity.FishInventoryEntity
	err = db.GetCollection("fishInventory").FindOne(ctx, bson.M{"_id": catch.Species.ID}).Decode(&fishInventoryData)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch fishInventory")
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
		"tagNumber":                    input.TagNumber,
		"story":                        input.Story,
		"sellerPricePerLbs":            catch.SellerPricePerLbs,
		"sellerTotalPrice":             catch.SellerPricePerLbs * input.TotalWeight,
		"buyerTotalPrice":              catch.BuyerPricePerLbs * input.TotalWeight,
		"totalWeight":                  input.TotalWeight,
		"updatedAt":                    time.Now().UTC(),
		"adminCatch.editBy.id":         adminData.Id,
		"adminCatch.editBy.type":       adminData.Role,
		"adminCatch.tagNumber":         input.TagNumber,
		"adminCatch.story":             input.Story,
		"adminCatch.sellerPricePerLbs": catch.SellerPricePerLbs,
		"adminCatch.sellerTotalPrice":  catch.SellerPricePerLbs * input.TotalWeight,
		"adminCatch.buyerTotalPrice":   catch.BuyerPricePerLbs * input.TotalWeight,
		"adminCatch.buyerPricePerLbs":  catch.BuyerPricePerLbs,
		"adminCatch.totalWeight":       input.TotalWeight,
		"adminCatch.updatedAt":         time.Now().UTC(),
	}

	if input.TotalBuyerPrice != nil {
		updateFields["buyerTotalPrice"] = *input.TotalBuyerPrice
		updateFields["adminCatch.buyerTotalPrice"] = *input.TotalBuyerPrice
	}

	if input.BuyerPricePerLbs != nil {
		updateFields["buyerTotalPrice"] = *input.BuyerPricePerLbs * input.TotalWeight
		updateFields["buyerPricePerLbs"] = *input.BuyerPricePerLbs
		updateFields["adminCatch.buyerPricePerLbs"] = *input.BuyerPricePerLbs
		updateFields["adminCatch.buyerTotalPrice"] = *input.BuyerPricePerLbs * input.TotalWeight
	}

	if input.SellerPricePerLbs != nil {
		updateFields["sellerTotalPrice"] = *input.SellerPricePerLbs * input.TotalWeight
		updateFields["sellerPricePerLbs"] = *input.SellerPricePerLbs
		updateFields["adminCatch.sellerPricePerLbs"] = *input.SellerPricePerLbs
		updateFields["adminCatch.sellerTotalPrice"] = *input.SellerPricePerLbs * input.TotalWeight
	}

	updateFields["images"] = append(input.OldPhotosUrls, newPhotosURLs...)
	updateFields["adminCatch.images"] = append(input.OldPhotosUrls, newPhotosURLs...)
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

		adjustedNewStock := (fishInventoryData.QuantityInStock - catch.TotalWeight) + input.TotalWeight
		fishInventoryNewUpdate := bson.M{
			"$set": bson.M{
				"quantityInStock": adjustedNewStock,
			},
		}

		_, err = db.GetCollection("fishInventory").UpdateOne(sessCtx, bson.M{"_id": catch.Species.ID}, fishInventoryNewUpdate)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to update stock of new fish inventory")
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
