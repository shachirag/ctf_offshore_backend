package auth

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"
	"strings"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func BuyerResetPassword(ctx context.Context, db *database.DB, input model.ResetPasswordRequestInput) (*model.Response, error) {
	var (
		buyerColl = db.GetCollection("buyer")
		buyer         entity.BuyerEntity
	)

	smallEmail := strings.ToLower(input.Email)

	err := buyerColl.FindOne(ctx, bson.M{"personalInfo.email": smallEmail}).Decode(&buyer)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("No buyer found with the provided email.")
		}
		return nil, gqlerror.Errorf("Internal server error while fetching the buyer: " + err.Error())
	}

	hashedPassword, err := utils.HashPassword(input.NewPassword)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to hash the password: " + err.Error())
	}

	_, err = buyerColl.UpdateOne(ctx, bson.M{"_id": buyer.Id}, bson.M{"$set": bson.M{"personalInfo.password": hashedPassword}})
	if err != nil {
		return nil, gqlerror.Errorf("Failed to update the password in the database: " + err.Error())
	}

	return &model.Response{
		Message: "Password Reset Successfully",
	}, nil
}
