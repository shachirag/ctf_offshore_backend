package fish

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func GetBuyerFishCatches(ctx context.Context, db *database.DB, fishId string) ([]*model.BuyerCatchesByFish, error) {
	var (
		catchColl = db.GetCollection("catch")
		orderColl = db.GetCollection("order")
	)

	fishObjId, err := primitive.ObjectIDFromHex(fishId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid fish Id")
	}

	orderFilter := bson.M{
		"items.catchId": bson.M{"$exists": true, "$ne": nil},
	}

	orderCursor, err := orderColl.Find(ctx, orderFilter)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch orders")
	}
	defer orderCursor.Close(ctx)

	var catchIDsInOrders []primitive.ObjectID
	for orderCursor.Next(ctx) {
		var order entity.OrderEntity
		err := orderCursor.Decode(&order)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to decode orders")
		}
		for _, item := range order.Items {
			if item.CatchId != primitive.NilObjectID {
				catchIDsInOrders = append(catchIDsInOrders, item.CatchId)
			}
		}
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	filter := bson.M{
		"status":     "approved",
		"species.id": fishObjId,
	}

	if len(catchIDsInOrders) > 0 {
		filter["_id"] = bson.M{"$nin": catchIDsInOrders}
	}

	cursor, err := catchColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch catch")
	}
	defer cursor.Close(ctx)

	var catchIds []primitive.ObjectID
	var fishInventoryData []*model.BuyerCatchesByFish
	var catches []entity.CatchEntity

	for cursor.Next(ctx) {
		var catch entity.CatchEntity
		if err := cursor.Decode(&catch); err != nil {
			return nil, gqlerror.Errorf("Failed to decode catch")
		}
		catchIds = append(catchIds, catch.Species.ID)
		catches = append(catches, catch)
	}

	if len(catchIds) == 0 {
		return []*model.BuyerCatchesByFish{}, nil
	}

	fishInventoryFilter := bson.M{
		"_id": bson.M{"$in": catchIds},
	}

	// var fishInventory []entity.FishInventoryEntity
	cursor, err = db.GetCollection("fishInventory").Find(ctx, fishInventoryFilter)
	if err != nil {
		return nil, gqlerror.Errorf("Internal server error while fetching the fish.")
	}
	defer cursor.Close(ctx)

	fishMap := make(map[primitive.ObjectID]entity.FishInventoryEntity)
	for cursor.Next(ctx) {
		var fish entity.FishInventoryEntity
		if err := cursor.Decode(&fish); err != nil {
			return nil, gqlerror.Errorf("Failed to decode fish inventory")
		}
		fishMap[fish.Id] = fish
	}

	for _, catch := range catches {
		fish, exists := fishMap[catch.Species.ID]
		if !exists {
			continue
		}
		image := ""
		if len(catch.Images) > 0 {
			image = catch.Images[0]
		}

		fishInventoryData = append(fishInventoryData, &model.BuyerCatchesByFish{
			ID:     catch.Id.Hex(),
			Weight: catch.TotalWeight,
			Image:  image,
			Price:  fish.BuyerPrice * catch.TotalWeight,
		})
	}

	return fishInventoryData, nil
}

// package fish

// import (
// 	"context"
// 	"ctfOffShore/database"
// 	"ctfOffShore/entity"
// 	"ctfOffShore/graph/model"

// 	"github.com/vektah/gqlparser/v2/gqlerror"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// 	"go.mongodb.org/mongo-driver/mongo/options"
// )

// func GetBuyerFishCatches(ctx context.Context, db *database.DB, fishId string) ([]*model.BuyerCatchesByFish, error) {
// 	var (
// 		catchColl = db.GetCollection("catch")
// 		orderColl = db.GetCollection("order")
// 	)

// 	fishObjId, err := primitive.ObjectIDFromHex(fishId)
// 	if err != nil {
// 		return nil, gqlerror.Errorf("invalid catch Id")
// 	}

// 	orderFilter := bson.M{
// 		"items": bson.M{
// 			"$elemMatch": bson.M{
// 				"catchId": bson.M{"$exists": true, "$ne": nil},
// 			},
// 		},
// 	}

// 	orderCursor, err := orderColl.Find(ctx, orderFilter)
// 	if err != nil {
// 		return nil, gqlerror.Errorf("Failed to fetch orders")
// 	}
// 	defer orderCursor.Close(ctx)

// 	var catchIDsInOrders []primitive.ObjectID
// 	for orderCursor.Next(ctx) {
// 		var order entity.OrderEntity
// 		err := orderCursor.Decode(&order)
// 		if err != nil {
// 			return nil, gqlerror.Errorf("Failed to decode orders")
// 		}
// 		for _, item := range order.Items {
// 			catchIDsInOrders = append(catchIDsInOrders, item.CatchId)
// 		}
// 	}

// 	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

// 	filter := bson.M{
// 		"status":     "approved",
// 		"species.id": fishObjId,
// 	}

// 	if len(catchIDsInOrders) > 0 {
// 		filter["_id"] = bson.M{"$nin": catchIDsInOrders}
// 	}

// 	cursor, err := catchColl.Find(ctx, filter, sortOptions)
// 	if err != nil {
// 		return nil, gqlerror.Errorf("Failed to fetch catch")
// 	}
// 	defer cursor.Close(ctx)

// 	var fishInventoryData []*model.BuyerCatchesByFish
// 	for cursor.Next(ctx) {
// 		var catch entity.CatchEntity
// 		if err := cursor.Decode(&catch); err != nil {
// 			return nil, gqlerror.Errorf("Failed to deocde catch")
// 		}
		
// 		fishInventoryFilter := bson.M{
// 			"_id": catch.Species.ID,
// 		}
	
// 		var fish entity.FishInventoryEntity
// 		err = db.GetCollection("fishInventory").FindOne(ctx, fishInventoryFilter).Decode(&fish)
// 		if err != nil {
// 			return nil, gqlerror.Errorf("Internal server error while fetching the fish.")
// 		}

// 		image := ""
// 		if len(catch.Images) > 0 {
// 			image = catch.Images[0]
// 		}

// 		fishInventoryData = append(fishInventoryData, &model.BuyerCatchesByFish{
// 			ID:     catch.Id.Hex(),
// 			Weight: catch.TotalWeight,
// 			Image:  image,
// 			Price:  fish.BuyerPrice * catch.TotalWeight,
// 		})

// 	}

// 	if len(fishInventoryData) == 0 {
// 		return []*model.BuyerCatchesByFish{}, nil
// 	}

// 	return fishInventoryData, nil

// }
