package delieveryboy

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func DeliveryStatus(ctx context.Context, db *database.DB, id string, role string, deliveryById string) (*model.Response, error) {
	var (
		catchColl = db.GetCollection("catch")
	)

	catchObjID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, gqlerror.Errorf("invalid catch Id")
	}

	deliveryByObjID, err := primitive.ObjectIDFromHex(deliveryById)
	if err != nil {
		return nil, gqlerror.Errorf("invalid delivery by Id")
	}

	orderFilter := bson.M{
		"items.catchId": catchObjID,
	}

	var order entity.OrderEntity
	err = db.GetCollection("order").FindOne(ctx, orderFilter).Decode(&order)
	if err != nil {
		return nil, gqlerror.Errorf("fish not ordered yet")
	}

	filter := bson.M{
		"_id": catchObjID,
	}

	update := bson.M{
		"$set": bson.M{
			"deliveryStatus.deliveryBy.id":     deliveryByObjID,
			"deliveryStatus.deliveryBy.type":   role,
			"deliveryStatus.status":            "delivered",
			"deliveryStatus.deliveryStartTime": order.DeliveryStartTime,
			"deliveryStatus.deliveryEndTime":   order.DeliveryEndTime,
		},
	}

	_, err = catchColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to insert trackInfo")
	}

	return &model.Response{
		Message: "Delivery Status Updated Successfully",
	}, nil
}
