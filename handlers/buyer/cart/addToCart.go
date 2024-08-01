package cart

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func AddToCart(ctx context.Context, db *database.DB, data model.AddToCartRequestInput) (*model.Response, error) {
	
	var (
		cartColl = db.GetCollection("cart")
		cart     entity.CartEntity
	)

	buyerData, err := utils.ExtractBuyerFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	catchObjID, err := primitive.ObjectIDFromHex(data.CatchID)
	if err != nil {
		return nil, gqlerror.Errorf("invalid catch Id")
	}

	var catch entity.CatchEntity
	err = db.GetCollection("catch").FindOne(ctx, bson.M{"_id": catchObjID}).Decode(&catch)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch catch")
	}

	fishObjID, err := primitive.ObjectIDFromHex(data.FishID)
	if err != nil {
		return nil, gqlerror.Errorf("invalid buyer Id")
	}

	filter := bson.M{
		"catchId": catchObjID,
		"buyerId": buyerData.Id,
	}

	count, err := cartColl.CountDocuments(ctx, filter)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to check cart data")
	}

	if count > 0 {
		return nil, gqlerror.Errorf("This catch already in cart")
	}

	id := primitive.NewObjectID()

	cart = entity.CartEntity{
		Id:            id,
		CatchId:       catchObjID,
		FishSpeciesId: fishObjID,
		BuyerId:       buyerData.Id,
		FishWeight:    catch.TotalWeight,
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
	}

	_, err = cartColl.InsertOne(ctx, cart)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to insert cart data")
	}

	return &model.Response{
		Message: "success",
	}, nil
}
