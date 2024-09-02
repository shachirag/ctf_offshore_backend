package order

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func AddOrder(ctx context.Context, db *database.DB, sesClient *ses.Client, data model.OrderRequestInput) (*model.OrderResponse, error) {
	var (
		orderColl = db.GetCollection("order")
		order     entity.OrderEntity
	)

	buyerData, err := utils.ExtractBuyerFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	itemIdsStrs := strings.Split(data.ItemIds, ",")
	var itemObjIDs []primitive.ObjectID
	for _, itemIdsStr := range itemIdsStrs {
		itemObjID, err := primitive.ObjectIDFromHex(itemIdsStr)
		if err != nil {
			return nil, gqlerror.Errorf("Invalid item ID")
		}
		itemObjIDs = append(itemObjIDs, itemObjID)
	}

	catchIdsStrs := strings.Split(data.CatchIds, ",")
	if len(itemIdsStrs) != len(catchIdsStrs) {
		return nil, gqlerror.Errorf("Mismatch between number of item IDs and catch IDs")
	}

	var catchObjIDs []primitive.ObjectID
	for _, catchIdsStr := range catchIdsStrs {
		catchObjID, err := primitive.ObjectIDFromHex(catchIdsStr)
		if err != nil {
			return nil, gqlerror.Errorf("Invalid catch ID")
		}
		catchObjIDs = append(catchObjIDs, catchObjID)
	}

	orderFilter := bson.M{
		"items": bson.M{
			"$elemMatch": bson.M{
				"catchId": bson.M{"$in": catchObjIDs},
			},
		},
	}

	var existingOrders []entity.OrderEntity
	cursor, err := orderColl.Find(ctx, orderFilter)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch existing orders")
	}
	if err = cursor.All(ctx, &existingOrders); err != nil {
		return nil, gqlerror.Errorf("Failed to decode existing orders cursor")
	}

	isAllAvailable := true
	for _, catchID := range catchObjIDs {
		for _, order := range existingOrders {
			for _, item := range order.Items {
				if item.CatchId == catchID {
					isAllAvailable = false
					break
				}
			}
			if !isAllAvailable {
				break
			}
		}
		if !isAllAvailable {
			break
		}
	}

	if !isAllAvailable {
		return &model.OrderResponse{
			IsAllAvailable: false,
		}, nil
	}

	var fishInventories []entity.FishInventoryEntity
	cursor, err = db.GetCollection("fishInventory").Find(ctx, bson.M{"_id": bson.M{"$in": itemObjIDs}})
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch fish inventory")
	}
	if err = cursor.All(ctx, &fishInventories); err != nil {
		return nil, gqlerror.Errorf("Failed to decode fish inventory cursor")
	}

	fishInventoriesHashMap := map[primitive.ObjectID]*entity.FishInventoryEntity{}
	for _, inventoryItem := range fishInventories {
		inventry := inventoryItem
		fishInventoriesHashMap[inventoryItem.Id] = &inventry
	}

	var catches []entity.CatchEntity
	cursor, err = db.GetCollection("catch").Find(ctx, bson.M{"_id": bson.M{"$in": catchObjIDs}})
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch catch details")
	}
	if err = cursor.All(ctx, &catches); err != nil {
		return nil, gqlerror.Errorf("Failed to decode catch details cursor")
	}

	var orderPrice float64
	var totalEarnings float64
	var items []entity.Item
	var productNames []string
	var itemQuantites []float64
	for _, catch := range catches {
		fishInventory := fishInventoriesHashMap[catch.Species.ID]

		earning := catch.BuyerTotalPrice - catch.SellerTotalPrice
		totalEarnings += earning

		item := entity.Item{
			Id:          fishInventory.Id,
			Image:       fishInventory.Image,
			Name:        fishInventory.SpeciesName,
			Price:       catch.BuyerTotalPrice,
			CatchId:     catch.Id,
			PricePerLbs: catch.BuyerPricePerLbs,
			Weight:      catch.TotalWeight,
			TagNumber:   catch.TagNumber,
		}
		itemQuantites = append(itemQuantites, catch.TotalWeight)
		productNames = append(productNames, fishInventory.SpeciesName)
		items = append(items, item)
		orderPrice += item.Price
	}

	deliveryDate, err := time.Parse("01/02/2006", data.DelieveryEstimation)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to convert delivery date")
	}

	deliveryStartTime, err := time.Parse(time.DateTime, data.DelieveryStartTime)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to convert delivery start time")
	}

	deliveryEndTime, err := time.Parse(time.DateTime, data.DelieveryEndTime)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to convert delivery end time")
	}

	deliveryDateInUtc := deliveryDate.UTC()
	deliveryStartTimeInUtc := deliveryStartTime.UTC()
	deliveryEndTimeInUtc := deliveryEndTime.UTC()

	currentCount, err := db.GetCollection("order").CountDocuments(ctx, bson.M{})
	if err != nil {
		return nil, gqlerror.Errorf("Failed to count documents")
	}

	orderId := fmt.Sprintf("%06d", currentCount+1)

	id := primitive.NewObjectID()

	order = entity.OrderEntity{
		Id:      id,
		Status:  "pending",
		OrderId: orderId,
		Items:   items,
		Buyer: entity.Buyer{
			Id:      buyerData.Id,
			Name:    buyerData.PersonalInfo.Name,
			Image:   buyerData.PersonalInfo.Image,
			Address: buyerData.PersonalInfo.Address,
		},
		DeliveryDate:      deliveryDateInUtc,
		DeliveryStartTime: deliveryStartTimeInUtc,
		DeliveryEndTime:   deliveryEndTimeInUtc,
		OrderPrice: entity.OrderPrice{
			TotalPrice: orderPrice,
		},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	session, err := db.GetMongoClient().StartSession()
	if err != nil {
		return nil, gqlerror.Errorf("Failed to start session")
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

		_, err = orderColl.InsertOne(sessCtx, order)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to place order")
		}

		_, err = db.GetCollection("cart").DeleteMany(sessCtx, bson.M{"buyerId": buyerData.Id})
		if err != nil {
			return nil, gqlerror.Errorf("Failed to clear cart")
		}

		earningFilter := bson.M{}

		var adminEarning entity.AdminEarningsEntity
		err = db.GetCollection("adminEarning").FindOne(sessCtx, earningFilter).Decode(&adminEarning)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to get admin earning")
		}

		earningUpdate := bson.M{
			"$set": bson.M{
				"totalEarnings": adminEarning.TotalEarnings + totalEarnings,
			},
		}

		_, err = db.GetCollection("adminEarning").UpdateOne(sessCtx, earningFilter, earningUpdate)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to clear cart")
		}

		var fishUpdates []mongo.WriteModel
		for _, item := range order.Items {
			fishFilter := bson.M{"_id": item.Id}
			fishUpdate := bson.M{
				"$inc": bson.M{"quantityInStock": -item.Weight},
			}
			updateModel := mongo.NewUpdateOneModel().SetFilter(fishFilter).SetUpdate(fishUpdate)
			fishUpdates = append(fishUpdates, updateModel)
		}

		if len(fishUpdates) > 0 {
			_, err = db.GetCollection("fishInventory").BulkWrite(sessCtx, fishUpdates, options.BulkWrite().SetOrdered(false))
			if err != nil {
				return nil, gqlerror.Errorf("Failed to update fish inventory")
			}
		}

		var catchUpdates []mongo.WriteModel
		for _, catchID := range catchObjIDs {
			catchFilter := bson.M{"_id": catchID}
			catchUpdate := bson.M{
				"$set": bson.M{"orderId": order.Id},
			}
			updateModel := mongo.NewUpdateOneModel().SetFilter(catchFilter).SetUpdate(catchUpdate)
			catchUpdates = append(catchUpdates, updateModel)
		}

		if len(catchUpdates) > 0 {
			_, err = db.GetCollection("catch").BulkWrite(sessCtx, catchUpdates, options.BulkWrite().SetOrdered(false))
			if err != nil {
				return nil, gqlerror.Errorf("Failed to update catch with orderId")
			}
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return nil, gqlerror.Errorf("Transaction failed: %v", err)
	}

	orderStartTime := deliveryStartTime.Format("15:04")
	orderEndTime := deliveryEndTime.Format("15:04")
	_, err = utils.SendOrderPlacedEmail(sesClient, buyerData.PersonalInfo.Email, buyerData.PersonalInfo.Name, orderId, orderPrice, deliveryDate.Format("01/02/2006"), orderStartTime, orderEndTime, productNames, itemQuantites)
	if err != nil {
		return nil, gqlerror.Errorf("Error sending order placed email: " + err.Error())
	}

	return &model.OrderResponse{
		IsAllAvailable: true,
	}, nil
}
