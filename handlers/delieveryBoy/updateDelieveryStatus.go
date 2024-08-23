package delieveryboy

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/graph/model"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func DeliveryStatus(ctx context.Context, db *database.DB, id string) (*model.Response, error) {
	var (
		catchColl = db.GetCollection("catch")
	)

	catchObjID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, gqlerror.Errorf("invalid catch Id")
	}

	filter := bson.M{
		"_id": catchObjID,
	}

	update := bson.M{
		"$set": bson.M{
			"deliveryStatus.status":   "delivered",
			"deliveryStatus.dateTime": time.Now().UTC(),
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
