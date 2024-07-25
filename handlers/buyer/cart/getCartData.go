package cart

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func GetCart(ctx context.Context, db *database.DB) ([]*model.CartListing, error) {
	var (
		cartColl = db.GetCollection("cart")
	)

	buyerData, err := utils.ExtractBuyerFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	filter := bson.M{
		"buyerId": buyerData.Id,
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := cartColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch cart")
	}
	defer cursor.Close(ctx)

	var cartData []*model.CartListing
	var fishSpeciesIDMap = make(map[string]primitive.ObjectID)
	var catchIDMap = make(map[string]primitive.ObjectID)
	for cursor.Next(ctx) {
		var cart entity.CartEntity
		if err := cursor.Decode(&cart); err != nil {
			return nil, gqlerror.Errorf("Failed to decode cart")
		}

		cartData = append(cartData, &model.CartListing{
			ID: cart.Id.Hex(),
		})

		fishSpeciesIDMap[cart.Id.Hex()] = cart.FishSpeciesId
		catchIDMap[cart.Id.Hex()] = cart.CatchId
	}

	if len(cartData) == 0 {
		return []*model.CartListing{}, nil
	}

	var fishSpeciesIDs []primitive.ObjectID
	for _, id := range fishSpeciesIDMap {
		fishSpeciesIDs = append(fishSpeciesIDs, id)
	}

	var catchIDs []primitive.ObjectID
	for _, id := range catchIDMap {
		catchIDs = append(catchIDs, id)
	}

	// log.Printf("Fish Species IDs: %+v\n", fishSpeciesIDs)
	// log.Printf("Catch IDs: %+v\n", catchIDs)

	fishDetails, err := FetchFishDetails(ctx, db, fishSpeciesIDs)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch fish details")
	}

	catchDetails, err := FetchCatchDetails(ctx, db, catchIDs)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch catch details")
	}

	catchInOrders, err := FetchCatchInOrders(ctx, db, catchIDs)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to check catch in orders")
	}

	for _, cartItem := range cartData {
		fishID := fishSpeciesIDMap[cartItem.ID]
		catchID := catchIDMap[cartItem.ID]
		if fish, exists := fishDetails[fishID]; exists {
			cartItem.Fish = &model.FishData{
				ID:          fish.Id.Hex(),
				Image:       fish.Image,
				Name:        fish.SpeciesName,
				PricePerLbs: fish.BuyerPrice,
			}
		}
		if catch, exists := catchDetails[catchID]; exists {
			cartItem.Catch = &model.CatchData{
				ID:          catch.Id.Hex(),
				Weight:      catch.TotalWeight,
				TagNumber:   catch.TagNumber,
				IsAvailable: !catchInOrders[catchID],
			}
			if cartItem.Fish != nil {
				cartItem.TotalPrice = cartItem.Catch.Weight * cartItem.Fish.PricePerLbs
			}
		}
	}

	return cartData, nil
}

func FetchFishDetails(ctx context.Context, db *database.DB, fishIDs []primitive.ObjectID) (map[primitive.ObjectID]entity.FishInventoryEntity, error) {
	fishDetails := make(map[primitive.ObjectID]entity.FishInventoryEntity)
	if len(fishIDs) > 0 {
		fishFilter := bson.M{"_id": bson.M{"$in": fishIDs}}
		fishCur, err := db.GetCollection("fishInventory").Find(ctx, fishFilter)
		if err != nil {
			return nil, err
		}
		defer fishCur.Close(ctx)

		for fishCur.Next(ctx) {
			var fish entity.FishInventoryEntity
			err := fishCur.Decode(&fish)
			if err != nil {
				return nil, err
			}
			fishDetails[fish.Id] = fish
		}
	}
	return fishDetails, nil
}

func FetchCatchDetails(ctx context.Context, db *database.DB, catchIDs []primitive.ObjectID) (map[primitive.ObjectID]entity.CatchEntity, error) {
	catchDetails := make(map[primitive.ObjectID]entity.CatchEntity)
	if len(catchIDs) > 0 {
		catchFilter := bson.M{"_id": bson.M{"$in": catchIDs}}
		catchCur, err := db.GetCollection("catch").Find(ctx, catchFilter)
		if err != nil {
			return nil, err
		}
		defer catchCur.Close(ctx)

		for catchCur.Next(ctx) {
			var catch entity.CatchEntity
			err := catchCur.Decode(&catch)
			if err != nil {
				return nil, err
			}
			catchDetails[catch.Id] = catch
		}
	}
	return catchDetails, nil
}

func FetchCatchInOrders(ctx context.Context, db *database.DB, catchIDs []primitive.ObjectID) (map[primitive.ObjectID]bool, error) {
	orderColl := db.GetCollection("order")
	catchInOrders := make(map[primitive.ObjectID]bool)

	filter := bson.M{
		"items": bson.M{
			"$elemMatch": bson.M{
				"catchId": bson.M{"$in": catchIDs},
			},
		},
	}

	cursor, err := orderColl.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var order entity.OrderEntity
		if err := cursor.Decode(&order); err != nil {
			return nil, err
		}
		for _, item := range order.Items {
			if contains(catchIDs, item.CatchId) {
				catchInOrders[item.CatchId] = true
			}
		}
	}

	for _, catchID := range catchIDs {
		if _, found := catchInOrders[catchID]; !found {
			catchInOrders[catchID] = false
		}
	}

	return catchInOrders, nil
}

func contains(slice []primitive.ObjectID, item primitive.ObjectID) bool {
	for _, elem := range slice {
		if elem == item {
			return true
		}
	}
	return false
}
