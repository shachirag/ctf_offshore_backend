package dashboard

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
)

func GetDashboardCounts(ctx context.Context, db *database.DB) (*model.GetDashboardData, error) {

	var (
		buyerColl         = db.GetCollection("buyer")
		sellerColl        = db.GetCollection("seller")
		fishInventoryColl = db.GetCollection("fishInventory")
		adminEarningColl  = db.GetCollection("adminEarning")
	)

	buyerFilter := bson.M{}
	sellerFilter := bson.M{
		"status":    "approved",
		"isDeleted": false,
	}
	fishInventoryFilter := bson.M{}

	earningFilter := bson.M{}

	var adminEarning entity.AdminEarningsEntity
	err := adminEarningColl.FindOne(ctx, earningFilter).Decode(&adminEarning)
	if err != nil {
		return nil, gqlerror.Errorf("Error while fetching documents: %v", err)
	}

	buyerCount, err1 := buyerColl.CountDocuments(ctx, buyerFilter)
	sellerCount, err2 := sellerColl.CountDocuments(ctx, sellerFilter)
	fishInventoryCount, err3 := fishInventoryColl.CountDocuments(ctx, fishInventoryFilter)

	if err1 != nil || err2 != nil || err3 != nil {
		return nil, gqlerror.Errorf("err while fetching documents")
	}

	return &model.GetDashboardData{
		TotalBuyers:      int(buyerCount),
		TotalSellers:     int(sellerCount),
		TotalFishSpecies: int(fishInventoryCount),
		TotalSales:       adminEarning.TotalEarnings,
	}, nil
}
