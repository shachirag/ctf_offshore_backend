package delieveryboy

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/graph/model"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func DeliveryStatus(ctx context.Context, db *database.DB, id string, role string, deliveryById string) (*model.Response, error) {
	var (
		trackInfoColl = db.GetCollection("trackInfo")
	)

	deliveryByObjID, err := primitive.ObjectIDFromHex(deliveryById)
	if err != nil {
		return nil, gqlerror.Errorf("invalid delivery by Id")
	}

	trackInfoFilter := bson.M{
		"trackInfoPersonId": deliveryByObjID,
	}

	update := bson.M{
		"$set": bson.M{
			"deliveryStatus.deliveryBy.id":    deliveryByObjID,
			"deliveryStatus.deliveryBy.type":  role,
			"deliveryStatus.status":           "delivered",
			"deliveryStatus.deliveryDateTime": time.Now().UTC(),
		},
	}

	opts := options.FindOneAndUpdate().SetSort(bson.D{{Key: "createdAt", Value: -1}})
	err = trackInfoColl.FindOneAndUpdate(ctx, trackInfoFilter, update, opts).Err()
	if err != nil {
		return nil, gqlerror.Errorf("Failed to update status note: " + err.Error())
	}

	return &model.Response{
		Message: "Delivery Status Updated Successfully",
	}, nil
}
