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
	for cursor.Next(ctx) {
		var cart entity.CartEntity
		if err := cursor.Decode(&cart); err != nil {
			return nil, gqlerror.Errorf("Failed to decode cart")
		}

		cartData = append(cartData, &model.CartListing{
			ID:     cart.Id.Hex(),
			Weight: cart.FishWeight,
		})

		fishSpeciesIDMap[cart.Id.Hex()] = cart.FishSpeciesId
	}

	if len(cartData) == 0 {
		return []*model.CartListing{}, nil
	}

	// Extract all unique fish species IDs for the query
	var fishSpeciesIDs []primitive.ObjectID
	for _, id := range fishSpeciesIDMap {
		fishSpeciesIDs = append(fishSpeciesIDs, id)
	}

	fishDetails, err := FetchFishDetails(ctx, db, fishSpeciesIDs)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch fish details")
	}

	for _, cartItem := range cartData {

		fishID := fishSpeciesIDMap[cartItem.ID]
		fish, exists := fishDetails[fishID]
		if exists {
			cartItem.Image = fish.Image
			cartItem.Name = fish.SpeciesName
			cartItem.PricePerLbs = fish.BuyerPrice
			cartItem.TotalPrice = cartItem.Weight * fish.BuyerPrice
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
