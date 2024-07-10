package fishinventory

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/graph/model"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func ChangePaymentStatus(ctx context.Context, db *database.DB, catchId string, status string) (*model.Response, error) {
	var (
		catchColl = db.GetCollection("catch")
	)

	catchObjId, err := primitive.ObjectIDFromHex(catchId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid catch Id")
	}

	filter := bson.M{"_id": catchObjId}

	update := bson.M{
		"$set": bson.M{
			"paymentStatus": status,
			"updatedAt":     time.Now().UTC(),
		},
	}

	updateRes, err := catchColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to update catch payment status")
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("No catch found")
	}

	return &model.Response{
		Message: "Status Updated Successfully",
	}, nil
}
