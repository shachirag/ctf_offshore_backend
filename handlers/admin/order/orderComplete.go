package order

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func CompleteOrder(ctx context.Context, db *database.DB, sesClient *ses.Client, orderId string, status string) (*model.Response, error) {
	var (
		orderColl = db.GetCollection("order")
		order     entity.OrderEntity
	)

	adminData, err := utils.ExtractAdminFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	orderObjId, err := primitive.ObjectIDFromHex(orderId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid order Id")
	}

	filter := bson.M{"_id": orderObjId}

	err = orderColl.FindOne(ctx, filter).Decode(&order)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("No order found")
		}
		return nil, gqlerror.Errorf("Internal server error while fetching the order.")
	}

	buyerFilter := bson.M{
		"_id": order.Buyer.Id,
	}

	var buyer entity.BuyerEntity
	err = db.GetCollection("buyer").FindOne(ctx, buyerFilter).Decode(&buyer)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("No buyer found")
		}
		return nil, gqlerror.Errorf("Internal server error while fetching the buyer.")
	}

	var productsNames []string
	var itemQuantities []float64

	for _, order := range order.Items {
		productsNames = append(productsNames, order.Name)
		itemQuantities = append(itemQuantities, order.Weight)
	}

	update := bson.M{
		"$set": bson.M{
			"completedBy.id":   adminData.Id,
			"completedBy.type": adminData.Role,
			"status":           status,
			"orderCompleted":   time.Now().UTC(),
			"updatedAt":        time.Now().UTC(),
		},
	}

	updateRes, err := orderColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to update order status")
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("No order found")
	}

	orderStartTime := order.DeliveryStartTime.Format("15:04")
	orderEndTime := order.DeliveryEndTime.Format("15:04")

	_, err = utils.SendOrderDeliveryEmail(sesClient, buyer.PersonalInfo.Email, buyer.PersonalInfo.Name, order.OrderId, order.DeliveryDate.Format("01/02/2006"), orderStartTime, orderEndTime, productsNames, itemQuantities)
	if err != nil {
		return nil, gqlerror.Errorf("Error sending order placed email: " + err.Error())
	}

	return &model.Response{
		Message: "Order Completed Successfully",
	}, nil
}
