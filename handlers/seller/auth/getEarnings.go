package auth

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
)

func GetSellerEarnings(ctx context.Context, db *database.DB) (*model.Earnings, error) {

	var (
		catchColl = db.GetCollection("catch")
	)

	sellerData, err := utils.ExtractSellerFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	catchFilter := bson.M{
		"status":   "approved",
		"sellerId": sellerData.Id,
	}

	cursor, err := catchColl.Find(ctx, catchFilter)
	if err != nil {
		return nil, gqlerror.Errorf("Error while fetching documents: %v", err)
	}
	defer cursor.Close(ctx)

	var totalEarnings float64
	var catchCount int

	for cursor.Next(ctx) {
		var catch entity.CatchEntity
		if err := cursor.Decode(&catch); err != nil {
			return nil, gqlerror.Errorf("Failed to decode catch document: %v", err)
		}

		totalEarnings += catch.TotalPrice
		catchCount++
	}

	return &model.Earnings{
		TotalEarnings: totalEarnings,
		TotalCatches:  int(catchCount),
	}, nil
}
