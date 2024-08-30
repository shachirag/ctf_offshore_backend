package dashboard

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetDashboardCounts(ctx context.Context, db *database.DB) (*model.GetDashboardData, error) {

	var (
		buyerColl         = db.GetCollection("buyer")
		sellerColl        = db.GetCollection("seller")
		fishInventoryColl = db.GetCollection("fishInventory")
		adminEarningColl  = db.GetCollection("adminEarning")
		consumerColl      = db.GetCollection("consumer")
	)

	buyerFilter := bson.M{}
	sellerFilter := bson.M{
		"status":    "approved",
		"isDeleted": false,
	}
	fishInventoryFilter := bson.M{}
	consumerFilter := bson.M{}

	earningFilter := bson.M{}

	var adminEarning entity.AdminEarningsEntity
	err := adminEarningColl.FindOne(ctx, earningFilter).Decode(&adminEarning)
	if err != nil {
		return nil, gqlerror.Errorf("Error while fetching documents: %v", err)
	}

	buyerCount, err1 := buyerColl.CountDocuments(ctx, buyerFilter)
	sellerCount, err2 := sellerColl.CountDocuments(ctx, sellerFilter)
	fishInventoryCount, err3 := fishInventoryColl.CountDocuments(ctx, fishInventoryFilter)
	consumerCount, err4 := consumerColl.CountDocuments(ctx, consumerFilter)

	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		return nil, gqlerror.Errorf("err while fetching documents")
	}

	orderFilter := bson.M{}
	cursor, err := db.GetCollection("order").Find(ctx, orderFilter)
	if err != nil {
		return nil, gqlerror.Errorf("Error while fetching completed orders")
	}
	defer cursor.Close(ctx)

	totalEarnings := 0.0

	for cursor.Next(ctx) {
		var order entity.OrderEntity
		if err := cursor.Decode(&order); err != nil {
			return nil, gqlerror.Errorf("Error while decoding order")
		}

		for _, item := range order.Items {
			var fishInventory entity.FishInventoryEntity
			fishFilter := bson.M{"_id": item.Id}
			if err := fishInventoryColl.FindOne(ctx, fishFilter).Decode(&fishInventory); err != nil {
				if err == mongo.ErrNoDocuments {
					continue
				}
				return nil, gqlerror.Errorf("Error while fetching fish inventory")
			}

			earning := (fishInventory.BuyerPrice - fishInventory.SellerPrice) * item.Weight
			totalEarnings += earning

		}
	}

	return &model.GetDashboardData{
		TotalBuyers:      int(buyerCount),
		TotalSellers:     int(sellerCount),
		TotalFishSpecies: int(fishInventoryCount),
		TotalConsumers:   int(consumerCount),
		TotalSales:       adminEarning.TotalEarnings,
	}, nil
}
