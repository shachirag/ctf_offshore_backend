package order

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func CompleteOrder(ctx context.Context, db *database.DB, orderId string, status string) (*model.Response, error) {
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

	return &model.Response{
		Message: "Order Completed Successfully",
	}, nil
}
