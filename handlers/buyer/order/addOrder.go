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

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func AddOrder(ctx context.Context, db *database.DB, data model.OrderRequestInput) (*model.Response, error) {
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

	var fishInventories []entity.FishInventoryEntity
	cursor, err := db.GetCollection("fishInventory").Find(ctx, bson.M{"_id": bson.M{"$in": itemObjIDs}})
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch fish inventory")
	}
	if err = cursor.All(ctx, &fishInventories); err != nil {
		return nil, gqlerror.Errorf("Failed to decode fish inventory cursor")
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
	var items []entity.Item
	for i, fishInventory := range fishInventories {
		catch := catches[i]
		price := fishInventory.BuyerPrice * catch.TotalWeight

		item := entity.Item{
			Id:          fishInventory.Id,
			Image:       fishInventory.Image,
			Name:        fishInventory.SpeciesName,
			Price:       price,
			CatchId:     catch.Id,
			PricePerLbs: fishInventory.BuyerPrice,
			Weight:      catch.TotalWeight,
		}

		items = append(items, item)
		orderPrice += item.Price
	}

	deliveryDateTime, err := time.Parse(time.DateTime, data.DelieveryEstimation)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to convert delivery date and time")
	}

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
		DeliveryEstimation: deliveryDateTime,
		OrderPrice: entity.OrderPrice{
			TotalPrice: orderPrice,
		},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	_, err = orderColl.InsertOne(ctx, order)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to place order")
	}

	_, err = db.GetCollection("cart").DeleteMany(ctx, bson.M{"buyerId": buyerData.Id})
	if err != nil {
		return nil, gqlerror.Errorf("Failed to clear cart")
	}

	return &model.Response{
		Message: "Order Created Successfully",
	}, nil
}
