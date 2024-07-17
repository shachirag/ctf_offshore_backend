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

func SellerResetPassword(ctx context.Context, db *database.DB, input model.ResetPasswordRequestInput) (*model.Response, error) {
	var (
		sellerColl = db.GetCollection("seller")
		seller     entity.SellerEntity
	)

	smallEmail := strings.ToLower(input.Email)

	err := sellerColl.FindOne(ctx, bson.M{"signUpInfo.email": smallEmail, "isDeleted": false}).Decode(&seller)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("No seller found with the provided email.")
		}
		return nil, gqlerror.Errorf("Internal server error while fetching the seller: " + err.Error())
	}

	hashedPassword, err := utils.HashPassword(input.NewPassword)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to hash the password: " + err.Error())
	}

	_, err = sellerColl.UpdateOne(ctx, bson.M{"_id": seller.Id}, bson.M{"$set": bson.M{"signUpInfo.password": hashedPassword}})
	if err != nil {
		return nil, gqlerror.Errorf("Failed to update the password in the database: " + err.Error())
	}

	return &model.Response{
		Message: "Password Reset Successfully",
	}, nil
}
