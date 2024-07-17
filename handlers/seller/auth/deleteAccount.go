package auth

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
)

func DeleteSellerAccount(ctx context.Context, db *database.DB) (*model.Response, error) {
	var (
		sellerColl = db.GetCollection("seller")
	)

	sellerData, err := utils.ExtractSellerFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	filter := bson.M{"_id": sellerData.Id}

	update := bson.M{
		"$set": bson.M{
			"isDeleted": true,
		},
	}

	updateRes, err := sellerColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to delete account")
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("No seller found")
	}

	return &model.Response{
		Message: "Account Deleted Successfully",
	}, nil
}
