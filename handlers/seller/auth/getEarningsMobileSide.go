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

func GetTotalEarningsMobile(ctx context.Context, db *database.DB) (*model.MobileEarnings, error) {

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

	approvedCatchFilter := bson.M{
		"status":    "approved",
		"sellerId":  sellerData.Id,
		"isDeleted": false,
	}

	rejectedFilter := bson.M{
		"status":    "rejected",
		"isDeleted": false,
		"sellerId":  sellerData.Id,
	}

	totalCatchesFilter := bson.M{
		"sellerId":  sellerData.Id,
		"isDeleted": false,
	}

	var seller entity.SellerEntity
	err = db.GetCollection("seller").FindOne(ctx, sellerFilter).Decode(&seller)
	if err != nil {
		return nil, gqlerror.Errorf("Error while fetching documents: %v", err)
	}

	rejectedCatchCount, err1 := catchColl.CountDocuments(ctx, rejectedFilter)
	totalCatchesCount, err2 := catchColl.CountDocuments(ctx, totalCatchesFilter)
	approvedCatchesCount, err3 := catchColl.CountDocuments(ctx, approvedCatchFilter)

	if err1 != nil || err2 != nil || err3 != nil {
		return nil, gqlerror.Errorf("err while fetching documents")
	}

	return &model.MobileEarnings{
		TotalEarnings:        seller.TotalEarnings,
		TotalCatches:         int(totalCatchesCount),
		TotalApprovedCatches: int(approvedCatchesCount),
		TotalRejectedCatches: int(rejectedCatchCount),
	}, nil
}
