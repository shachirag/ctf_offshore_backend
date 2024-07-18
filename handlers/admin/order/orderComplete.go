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
	"go.mongodb.org/mongo-driver/mongo/options"
)

func CompleteOrder(ctx context.Context, db *database.DB, orderId string, status string) (*model.Response, error) {
	var (
		orderColl = db.GetCollection("order")
		order     entity.OrderEntity
	)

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
			"status":         status,
			"orderCompleted": time.Now().UTC(),
			"updatedAt":      time.Now().UTC(),
		},
	}

	session, err := db.GetMongoClient().StartSession()
	if err != nil {
		return nil, gqlerror.Errorf("Failed to start session")
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

		updateRes, err := orderColl.UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to update order status")
		}

		if updateRes.MatchedCount == 0 {
			return nil, gqlerror.Errorf("No order found")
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

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return nil, gqlerror.Errorf("Transaction failed: %v", err)
	}

	return &model.Response{
		Message: "Order Completed Successfully",
	}, nil
}
