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

	sellerFilter := bson.M{
		"_id": sellerData.Id,
	}

	var seller entity.SellerEntity
	err = db.GetCollection("seller").FindOne(ctx, sellerFilter).Decode(&seller)
	if err != nil {
		return nil, gqlerror.Errorf("Error while fetching documents: %v", err)
	}

	catchFilter := bson.M{
		"status":    "approved",
		"sellerId":  sellerData.Id,
		"isDeleted": false,
	}

	catchCount, err := catchColl.CountDocuments(ctx, catchFilter)
	if err != nil {
		return nil, gqlerror.Errorf("Error while fetching documents: %v", err)
	}

	return &model.Earnings{
		TotalEarnings: seller.TotalEarnings,
		TotalCatches:  int(catchCount),
	}, nil
}
