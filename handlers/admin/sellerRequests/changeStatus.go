package sellerRequests

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func ChangeStatus(ctx context.Context, db *database.DB, sellerId string, status string) (*model.Response, error) {
	var (
		sellerColl = db.GetCollection("seller")
	)

	adminData, err := utils.ExtractAdminFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	sellerObjId, err := primitive.ObjectIDFromHex(sellerId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid seller Id")
	}

	filter := bson.M{"_id": sellerObjId}

	update := bson.M{
		"$set": bson.M{
			"status":          status,
			"approvedBy.id":   adminData.Id,
			"approvedBy.type": adminData.Role,
			"updatedAt":       time.Now().UTC(),
		},
	}

	updateRes, err := sellerColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to update seller status")
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("No seller found")
	}

	return &model.Response{
		Message: "Status Updated Successfully",
	}, nil
}
