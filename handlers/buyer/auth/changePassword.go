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

func BuyerChangePassword(ctx context.Context, db *database.DB, input model.ChangePasswordRequestInput) (*model.Response, error) {
	var (
		buyerColl = db.GetCollection("buyer")
	)

	buyerData, err := utils.ExtractBuyerFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	filter := bson.M{"_id": buyerData.Id}

	result := buyerColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("buyer not found")
		}

		return nil, gqlerror.Errorf("Error finding buyer")
	}

	var buyer entity.BuyerEntity
	err = result.Decode(&buyer)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to decode buyer")
	}

	if input.CurrentPassword != "" {
		err = bcrypt.CompareHashAndPassword([]byte(buyer.PersonalInfo.Password), []byte(input.CurrentPassword))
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
			"personalInfo.password": string(hashedNewPassword),
		},
	}

	updateRes, err := buyerColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to update password")
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("buyer not found")
	}

	return &model.Response{
		Message: "Password Changed Successfully",
	}, nil
}
