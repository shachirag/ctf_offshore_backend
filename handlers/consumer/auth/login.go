package auth

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"os"
	"strings"
	"time"

	jtoken "github.com/golang-jwt/jwt/v4"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

func ConsumerLogin(ctx context.Context, db *database.DB, input model.LoginRequestInput) (*model.ConsumerLoginResponse, error) {
	consumerColl := db.GetCollection("consumer")

	smallEmail := strings.ToLower(input.Email)

	filter := bson.M{
		"email": smallEmail,
	}

	var consumer entity.ConsumerEntity
	err := consumerColl.FindOne(ctx, filter).Decode(&consumer)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("Invalid credentials")
		}
		return nil, gqlerror.Errorf("Error occurred while fetching consumer: " + err.Error())
	}

	err = bcrypt.CompareHashAndPassword([]byte(consumer.Password), []byte(strings.TrimSpace(input.Password)))
	if err != nil {
		return nil, gqlerror.Errorf("Invalid credentials")
	}

	secret := os.Getenv("JWT_SECRET_KEY")
	if secret == "" {
		return nil, gqlerror.Errorf("JWT secret key not found.")
	}

	claims := jtoken.MapClaims{
		"Id":    consumer.Id,
		"email": consumer.Email,
		"role":  "consumer",
		"exp":   time.Now().Add(6 * 30 * 24 * time.Hour).Unix(),
	}

	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(secret))
	if err != nil {
		return nil, gqlerror.Errorf("Failed to generate JWT token: " + err.Error())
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
		Token:           signedToken,
	}, nil
}
