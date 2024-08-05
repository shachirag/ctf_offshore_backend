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

func AdminBuyerOrderDetail(ctx context.Context, db *database.DB, orderId string) (*model.AdminBuyerOrderDetail, error) {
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

	items := make([]*model.AdminBuyerItemDetail, len(order.Items))
	for i, item := range order.Items {
		items[i] = convertEntityItemToModelItemDetail(&item)
	}

	return &model.AdminBuyerOrderDetail{
		ID:                  order.Id.Hex(),
		OrderID:             order.OrderId,
		Status:              order.Status,
		Address:             order.Buyer.Address,
		BuyerName:           &order.Buyer.Name,
		TotalAmount:         order.OrderPrice.TotalPrice,
		DelieveryEstimation: order.DeliveryDate.Format("01/02/2006"),
		DelieveryStartTime:  order.DeliveryStartTime.Format(time.RFC3339),
		DelieveryEndTime:    order.DeliveryEndTime.Format(time.RFC3339),
		Items:               items,
	}, nil
}

func convertEntityItemToModelItemDetail(item *entity.Item) *model.AdminBuyerItemDetail {
	return &model.AdminBuyerItemDetail{
		ID:          item.Id.Hex(),
		Name:        item.Name,
		Image:       item.Image,
		CatchID:     item.CatchId.Hex(),
		Price:       item.Price,
		PricePerLbs: item.PricePerLbs,
		Weight:      item.Weight,
	}
}
