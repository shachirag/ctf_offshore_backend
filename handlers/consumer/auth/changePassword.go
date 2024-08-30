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

func ConsumerChangePassword(ctx context.Context, db *database.DB, input model.ChangePasswordRequestInput) (*model.Response, error) {
	var (
		consumerColl = db.GetCollection("consumer")
	)

	consumerData, err := utils.ExtractConsumerFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	filter := bson.M{"_id": consumerData.Id}

	result := consumerColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("consumer not found")
		}

		return nil, gqlerror.Errorf("Error finding consumer")
	}

	var consumer entity.ConsumerEntity
	err = result.Decode(&consumer)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to decode consumer")
	}

	if input.CurrentPassword != "" {
		err = bcrypt.CompareHashAndPassword([]byte(consumer.Password), []byte(input.CurrentPassword))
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
			"password": string(hashedNewPassword),
		},
	}

	updateRes, err := consumerColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to update password")
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("consumer not found")
	}

	return &model.Response{
		Message: "Password Changed Successfully",
	}, nil
}
