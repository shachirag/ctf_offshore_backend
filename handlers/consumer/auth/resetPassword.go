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

func ConsumerResetPassword(ctx context.Context, db *database.DB, input model.ResetPasswordRequestInput) (*model.Response, error) {
	var (
		consumerColl = db.GetCollection("consumer")
		consumer     entity.ConsumerEntity
	)

	smallEmail := strings.ToLower(input.Email)

	filter := bson.M{
		"email": smallEmail,
	}

	err := consumerColl.FindOne(ctx, filter).Decode(&consumer)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("No consumer found with the provided email.")
		}
		return nil, gqlerror.Errorf("Internal server error while fetching the consumer: " + err.Error())
	}

	hashedPassword, err := utils.HashPassword(input.NewPassword)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to hash the password: " + err.Error())
	}

	_, err = consumerColl.UpdateOne(ctx, bson.M{"_id": consumer.Id}, bson.M{"$set": bson.M{"password": hashedPassword}})
	if err != nil {
		return nil, gqlerror.Errorf("Failed to update the password in the database: " + err.Error())
	}

	return &model.Response{
		Message: "Password Reset Successfully",
	}, nil
}
