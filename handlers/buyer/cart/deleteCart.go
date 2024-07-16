package cart

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func DeletedCart(ctx context.Context, db *database.DB, cartId string) (*model.Response, error) {
	var (
		cartColl = db.GetCollection("cart")
	)

	cartObjId, err := primitive.ObjectIDFromHex(cartId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid cart Id")
	}

	filter := bson.M{"_id": cartObjId}

	_, err = cartColl.DeleteOne(ctx, filter)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to delete cart")
	}

	return &model.Response{
		Message: "Cart deleted Successfully",
	}, nil
}
