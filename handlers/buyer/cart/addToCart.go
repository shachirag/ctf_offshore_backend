package cart

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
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

	fishObjID, err := primitive.ObjectIDFromHex(data.FishID)
	if err != nil {
		return nil, gqlerror.Errorf("invalid buyer Id")
	}

	id := primitive.NewObjectID()

	cart = entity.CartEntity{
		Id:            id,
		CatchId:       catchObjID,
		FishSpeciesId: fishObjID,
		BuyerId:       buyerData.Id,
		FishWeight:    data.FishWeight,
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
