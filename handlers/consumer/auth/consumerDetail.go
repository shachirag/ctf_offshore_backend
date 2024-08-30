package auth

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func ConsumerDetail(ctx context.Context, db *database.DB) (*model.ConsumerLoginResponse, error) {
	var consumer entity.ConsumerEntity

	consumerData, err := utils.ExtractConsumerFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	filter := bson.M{
		"_id": consumerData.Id,
	}

	consumerColl := db.GetCollection("consumer")

	err = consumerColl.FindOne(ctx, filter).Decode(&consumer)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("consumer not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch consumer")
	}

	return &model.ConsumerLoginResponse{
		ID:        consumer.Id.Hex(),
		FirstName: consumer.FirstName,
		LastName:  consumer.LastName,
		Email:     consumer.Email,
		Image:     consumer.Image,
		PhoneNumber: &model.PhoneNumber{
			DialCode:    consumer.PhoneNumber.DialCode,
			Number:      consumer.PhoneNumber.Number,
			CountryCode: consumer.PhoneNumber.CountryCode,
		},
		InstagramHandle: consumer.InstagramHandle,
		FacebookHandle:  consumer.FacebookHandle,
		CreatedAt:       consumer.CreatedAt.Format(time.DateTime),
		UpdatedAt:       consumer.UpdatedAt.Format(time.DateTime),
		Token:           "",
	}, nil
}
