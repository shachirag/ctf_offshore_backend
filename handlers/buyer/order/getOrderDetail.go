package order

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func BuyerOrderDetail(ctx context.Context, db *database.DB, orderId string) (*model.BuyerOrderDetail, error) {
	var order entity.OrderEntity

	orderObjID, err := primitive.ObjectIDFromHex(orderId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid order Id")
	}

	orderColl := db.GetCollection("order")

	err = orderColl.FindOne(ctx, bson.M{"_id": orderObjID}).Decode(&order)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("order not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch order")
	}

	items := make([]*model.ItemDetail, len(order.Items))
	for i, item := range order.Items {
		items[i] = convertEntityItemToModelItemDetail(&item)
	}

	return &model.BuyerOrderDetail{
		ID:                  order.Id.Hex(),
		OrderID:             order.OrderId,
		Status:              order.Status,
		Address:             order.Buyer.Address,
		TotalAmount:         order.OrderPrice.TotalPrice,
		DelieveryEstimation: order.DeliveryDate.Format("01/02/2006"),
		DelieveryStartTime:  order.DeliveryStartTime.Format(time.RFC3339),
		DelieveryEndTime:    order.DeliveryEndTime.Format(time.RFC3339),
		Items:               items,
	}, nil
}

func convertEntityItemToModelItemDetail(item *entity.Item) *model.ItemDetail {
	return &model.ItemDetail{
		ID:          item.Id.Hex(),
		Name:        item.Name,
		Image:       item.Image,
		Price:       item.Price,
		CatchID:     item.CatchId.Hex(),
		TagNumber:   item.TagNumber,
		PricePerLbs: item.PricePerLbs,
		Weight:      item.Weight,
	}
}
