package fishinventory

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

func EditFishInventory(ctx context.Context, db *database.DB, fishInventoryId string, input model.EditFishInventoryRequestInput) (*model.Response, error) {
	var (
		fishInventoryColl = db.GetCollection("fishInventory")
	)

	fishInventoryObjID, err := primitive.ObjectIDFromHex(fishInventoryId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid fishInventory Id")
	}

	// Filter to exclude catches that are part of existing orders
	orderFilter := bson.M{
		"items.catchId": bson.M{"$exists": true, "$ne": nil},
	}

	orderCursor, err := db.GetCollection("order").Find(ctx, orderFilter)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch orders")
	}
	defer orderCursor.Close(ctx)

	var catchIDsInOrders []primitive.ObjectID
	for orderCursor.Next(ctx) {
		var order entity.OrderEntity
		err := orderCursor.Decode(&order)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to decode orders")
		}
		for _, item := range order.Items {
			catchIDsInOrders = append(catchIDsInOrders, item.CatchId)
		}
	}

	filter := bson.M{"_id": fishInventoryObjID}

	var fishImageURL string
	if input.NewImageFile != nil {
		file := input.NewImageFile.File
		fileHeader := input.NewImageFile.Filename

		fileExtension := filepath.Ext(fileHeader)
		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("fishInventory/%v-pic%v", id.Hex(), fileExtension)

		fishImageURL, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to upload image")
		}
	} else {
		fishImageURL = input.OldImageURL
	}

	update := bson.M{
		"$set": bson.M{
			"speciesName": input.SpeciesName,
			"sellerPrice": float64(input.SellerPrice),
			"buyerPrice":  float64(input.BuyerPrice),
			"image":       fishImageURL,
			"updatedAt":   time.Now().UTC(),
		},
	}

	session, err := db.GetMongoClient().StartSession()
	if err != nil {
		return nil, gqlerror.Errorf("Failed to start session")
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

		updateRes, err := fishInventoryColl.UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to update fishInventory")
		}

		if updateRes.MatchedCount == 0 {
			return nil, gqlerror.Errorf("No fishInventory found")
		}

		catchFilter := bson.M{
			"species.id": fishInventoryObjID,
			"isDeleted":  false,
		}

		if len(catchIDsInOrders) > 0 {
			catchFilter["_id"] = bson.M{"$nin": catchIDsInOrders}
		}

		// Update catches based on totalWeight
		catchCursor, err := db.GetCollection("catch").Find(sessCtx, catchFilter)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to fetch catches")
		}
		defer catchCursor.Close(sessCtx)

		for catchCursor.Next(sessCtx) {
			var catch entity.CatchEntity
			err := catchCursor.Decode(&catch)
			if err != nil {
				return nil, gqlerror.Errorf("Failed to decode catch")
			}

			totalWeight := catch.TotalWeight

			catchUpdate := bson.M{
				"$set": bson.M{
					"sellerTotalPrice":  input.SellerPrice * totalWeight,
					"sellerPricePerLbs": input.SellerPrice,
					"buyerTotalPrice":   input.BuyerPrice * totalWeight,
					"buyerPricePerLbs":  input.BuyerPrice,
					"updatedAt":         time.Now().UTC(),
				},
			}

			_, err = db.GetCollection("catch").UpdateOne(sessCtx, bson.M{"_id": catch.Id}, catchUpdate)
			if err != nil {
				return nil, gqlerror.Errorf("Failed to update catch with ID %v", catch.Id.Hex())
			}
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return nil, gqlerror.Errorf("Transaction failed: %v", err)
	}

	return &model.Response{
		Message: "Fish Inventory Updated Successfully",
	}, nil
}
