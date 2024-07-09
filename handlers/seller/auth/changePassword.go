package auth

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

func SellerChangePassword(ctx context.Context, db *database.DB, input model.ChangePasswordRequestInput) (*model.Response, error) {
	var (
		sellerColl = db.GetCollection("seller")
	)

	sellerData, err := utils.ExtractSellerFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	filter := bson.M{"_id": sellerData.Id}

	result := sellerColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("seller not found")
		}

		return nil, gqlerror.Errorf("Error finding seller")
	}

	var seller entity.SellerEntity
	err = result.Decode(&seller)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to decode seller")
	}

	if input.CurrentPassword != "" {
		err = bcrypt.CompareHashAndPassword([]byte(seller.SignUpInfo.Password), []byte(input.CurrentPassword))
		if err != nil {
			return nil, gqlerror.Errorf("Current Password is Incorrect")
		}
	}

	hashedNewPassword, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), 6)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to hash new password")
	}

	update := bson.M{
		"$set": bson.M{
			"signUpInfo.password": string(hashedNewPassword),
		},
	}

	updateRes, err := sellerColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to update password")
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("seller not found")
	}

	return &model.Response{
		Message: "Password Changed Successfully",
	}, nil
}
