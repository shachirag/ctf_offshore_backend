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

	approvedCatchFilter := bson.M{
		"status":   "approved",
		"sellerId": sellerData.Id,
	}

	rejectedFilter := bson.M{
		"status":   "rejected",
		"sellerId": sellerData.Id,
	}

	totalCatchesFilter := bson.M{
		"sellerId": sellerData.Id,
	}

	rejectedCatchCount, err1 := catchColl.CountDocuments(ctx, rejectedFilter)
	totalCatchesCount, err2 := catchColl.CountDocuments(ctx, totalCatchesFilter)

	if err1 != nil || err2 != nil {
		return nil, gqlerror.Errorf("err while fetching documents")
	}

	cursor, err := catchColl.Find(ctx, approvedCatchFilter)
	if err != nil {
		return nil, gqlerror.Errorf("Error while fetching documents: %v", err)
	}
	defer cursor.Close(ctx)

	var totalEarnings float64
	var approvedCatchCount int

	for cursor.Next(ctx) {
		var catch entity.CatchEntity
		if err := cursor.Decode(&catch); err != nil {
			return nil, gqlerror.Errorf("Failed to decode catch document: %v", err)
		}

		totalEarnings += catch.TotalPrice
		approvedCatchCount++
	}

	return &model.MobileEarnings{
		TotalEarnings:        totalEarnings,
		TotalCatches:         int(totalCatchesCount),
		TotalApprovedCatches: int(approvedCatchCount),
		TotalRejectedCatches: int(rejectedCatchCount),
	}, nil
}
