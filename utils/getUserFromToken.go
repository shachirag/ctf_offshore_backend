package utils

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/middleware"

	"github.com/golang-jwt/jwt/v4"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func ExtractClaimsFromContext(ctx context.Context) (jwt.MapClaims, error) {
	claims, ok := ctx.Value(middleware.UserClaimsKey).(jwt.MapClaims)
	if !ok {
		return nil, gqlerror.Errorf("no claims found in context")
	}
	return claims, nil
}

func ExtractSellerFromContext(ctx context.Context, db *database.DB) (*entity.SellerEntity, error) {
	claims, err := ExtractClaimsFromContext(ctx)
	if err != nil {
		return nil, err
	}

	sellerIDHex, ok := claims["Id"].(string)
	if !ok {
		return nil, gqlerror.Errorf("seller ID not found in token claims")
	}

	sellerID, err := primitive.ObjectIDFromHex(sellerIDHex)
	if err != nil {
		return nil, gqlerror.Errorf("invalid seller ID format in token claims")
	}

	var seller entity.SellerEntity
	sellerColl := db.GetCollection("seller")
	err = sellerColl.FindOne(ctx, bson.M{"_id": sellerID}).Decode(&seller)
	if err != nil {
		return nil, gqlerror.Errorf("failed to fetch seller details: " + err.Error())
	}

	return &seller, nil
}

func ExtractConsumerFromContext(ctx context.Context, db *database.DB) (*entity.ConsumerEntity, error) {
	claims, err := ExtractClaimsFromContext(ctx)
	if err != nil {
		return nil, err
	}

	consumerIDHex, ok := claims["Id"].(string)
	if !ok {
		return nil, gqlerror.Errorf("consumer ID not found in token claims")
	}

	consumerID, err := primitive.ObjectIDFromHex(consumerIDHex)
	if err != nil {
		return nil, gqlerror.Errorf("invalid consumer ID format in token claims")
	}

	var consumer entity.ConsumerEntity
	consumerColl := db.GetCollection("consumer")
	err = consumerColl.FindOne(ctx, bson.M{"_id": consumerID}).Decode(&consumer)
	if err != nil {
		return nil, gqlerror.Errorf("failed to fetch consumer details: " + err.Error())
	}

	return &consumer, nil
}

func ExtractBuyerFromContext(ctx context.Context, db *database.DB) (*entity.BuyerEntity, error) {
	claims, err := ExtractClaimsFromContext(ctx)
	if err != nil {
		return nil, err
	}

	buyerIDHex, ok := claims["Id"].(string)
	if !ok {
		return nil, gqlerror.Errorf("buyer ID not found in token claims")
	}

	buyerID, err := primitive.ObjectIDFromHex(buyerIDHex)
	if err != nil {
		return nil, gqlerror.Errorf("invalid buyer ID format in token claims")
	}

	var buyer entity.BuyerEntity
	buyerColl := db.GetCollection("buyer")
	err = buyerColl.FindOne(ctx, bson.M{"_id": buyerID}).Decode(&buyer)
	if err != nil {
		return nil, gqlerror.Errorf("failed to fetch buyer details: " + err.Error())
	}

	return &buyer, nil
}

func ExtractAdminFromContext(ctx context.Context, db *database.DB) (*entity.AdminEntity, error) {
	claims, err := ExtractClaimsFromContext(ctx)
	if err != nil {
		return nil, err
	}

	userIDHex, ok := claims["Id"].(string)
	if !ok {
		return nil, gqlerror.Errorf("admin ID not found in token claims")
	}

	adminID, err := primitive.ObjectIDFromHex(userIDHex)
	if err != nil {
		return nil, gqlerror.Errorf("invalid admin ID format in token claims")
	}

	var admin entity.AdminEntity
	adminColl := db.GetCollection("admin")
	err = adminColl.FindOne(ctx, bson.M{"_id": adminID}).Decode(&admin)
	if err != nil {
		return nil, gqlerror.Errorf("failed to fetch")
	}

	return &admin, nil
}
