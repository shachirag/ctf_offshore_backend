package auth

import (
	"context"
	"ctfOffShore/database"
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

	catchCount, err1 := catchColl.CountDocuments(ctx, catchFilter)

	if err1 != nil {
		return nil, gqlerror.Errorf("err while fetching documents")
	}

	return &model.Earnings{
		TotalEarnings: 0,
		TotalCatches:  int(catchCount),
	}, nil
}
