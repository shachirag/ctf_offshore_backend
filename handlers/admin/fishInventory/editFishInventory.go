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
	var fishInventoryColl = db.GetCollection("fishInventory")

	fishInventoryObjID, err := primitive.ObjectIDFromHex(fishInventoryId)
	if err != nil {
		return nil, gqlerror.Errorf("Invalid fishInventory Id")
	}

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
		if err := orderCursor.Decode(&order); err != nil {
			return nil, gqlerror.Errorf("Failed to decode orders")
		}
		for _, item := range order.Items {
			catchIDsInOrders = append(catchIDsInOrders, item.CatchId)
		}
	}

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
			"speciesName":   input.SpeciesName,
			"sellerPrice":   float64(input.SellerPrice),
			"buyerPrice":    float64(input.BuyerPrice),
			"consumerPrice": float64(input.ConsumerPrice),
			"image":         fishImageURL,
			"updatedAt":     time.Now().UTC(),
		},
	}

	session, err := db.GetMongoClient().StartSession()
	if err != nil {
		return nil, gqlerror.Errorf("Failed to start session")
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		updateRes, err := fishInventoryColl.UpdateOne(sessCtx, bson.M{"_id": fishInventoryObjID}, update)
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

		catchCursor, err := db.GetCollection("catch").Find(sessCtx, catchFilter)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to fetch catches")
		}
		defer catchCursor.Close(sessCtx)

		var updates []mongo.WriteModel

		for catchCursor.Next(sessCtx) {
			var catch entity.CatchEntity
			if err := catchCursor.Decode(&catch); err != nil {
				return nil, gqlerror.Errorf("Failed to decode catch")
			}

			sellerTotalPrice := input.SellerPrice * catch.TotalWeight
			buyerTotalPrice := input.BuyerPrice * catch.TotalWeight
			consumerTotalPrice := input.ConsumerPrice * catch.TotalWeight

			updateModel := mongo.NewUpdateOneModel().SetFilter(bson.M{"_id": catch.Id}).SetUpdate(bson.M{
				"$set": bson.M{
					"sellerTotalPrice":               sellerTotalPrice,
					"sellerPricePerLbs":              input.SellerPrice,
					"consumerPricePerLbs":            input.ConsumerPrice,
					"consumerTotalPrice":             consumerTotalPrice,
					"buyerTotalPrice":                buyerTotalPrice,
					"buyerPricePerLbs":               input.BuyerPrice,
					"adminCatch.buyerTotalPrice":     buyerTotalPrice,
					"adminCatch.buyerPricePerLbs":    input.BuyerPrice,
					"adminCatch.sellerTotalPrice":    sellerTotalPrice,
					"adminCatch.sellerPricePerLbs":   input.SellerPrice,
					"adminCatch.consumerTotalPrice":  consumerTotalPrice,
					"adminCatch.consumerPricePerLbs": input.ConsumerPrice,
					"updatedAt":                      time.Now().UTC(),
				},
			})

			updates = append(updates, updateModel)
		}

		if len(updates) > 0 {
			_, err = db.GetCollection("catch").BulkWrite(sessCtx, updates)
			if err != nil {
				return nil, gqlerror.Errorf("Failed to update catches")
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
