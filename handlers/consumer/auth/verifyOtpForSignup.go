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
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

func ConsumerVerifyOtpForSignup(ctx context.Context, db *database.DB, data model.ConsumerVerifyOtpForSignUpRequestInput) (*model.ConsumerLoginResponse, error) {
	var (
		otpColl      = db.GetCollection("otp")
		consumerColl = db.GetCollection("consumer")
		otpData      entity.OtpEntity
		consumer     entity.ConsumerEntity
	)

	if data.Otp == "" {
		return nil, gqlerror.Errorf("Otp is required")
	}

	smallEmail := strings.ToLower(data.Email)

	otpFilter := bson.M{"email": smallEmail}

	err := otpColl.FindOne(ctx, otpFilter, options.FindOne().SetSort(bson.M{"createdAt": -1})).Decode(&otpData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("Invalid Otp")
		}

		return nil, gqlerror.Errorf("Internal Server Error")
	}

	if data.Otp != otpData.Otp {
		return nil, gqlerror.Errorf("Invalid Otp")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to hash password")
	}

	filter := bson.M{
		"email": strings.ToLower(data.Email),
	}

	exists, err := consumerColl.CountDocuments(ctx, filter)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to count consumer")
	}

	if exists > 0 {
		return nil, gqlerror.Errorf("Email is already in use")
	}

	id := primitive.NewObjectID()

	consumer = entity.ConsumerEntity{
		Id:        id,
		FirstName: data.FirstName,
		LastName:  data.LastName,
		Email:     data.Email,
		Image:     consumer.Image,
		PhoneNumber: entity.PhoneNumber{
			DialCode:    data.PhoneNumber.DialCode,
			Number:      data.PhoneNumber.Number,
			CountryCode: data.PhoneNumber.CountryCode,
		},
		Password:        string(hashedPassword),
		InstagramHandle: data.InstagramHandle,
		FacebookHandle:  data.FacebookHandle,
		CreatedAt:       time.Now().UTC(),
		UpdatedAt:       time.Now().UTC(),
	}

	_, err = consumerColl.InsertOne(ctx, consumer)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to insert seller")
	}

	_secret := os.Getenv("JWT_SECRET_KEY")

	month := (time.Hour * 24) * 30
	claims := jtoken.MapClaims{
		"Id":    consumer.Id,
		"email": smallEmail,
		"role":  "consumer",
		"exp":   time.Now().Add(month * 6).Unix(),
	}

	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	_token, err := token.SignedString([]byte(_secret))
	if err != nil {
		return nil, gqlerror.Errorf("Token is not valid")
	}

	return &model.ConsumerLoginResponse{
		ID:        id.Hex(),
		FirstName: data.FirstName,
		LastName:  data.LastName,
		Email:     data.Email,
		Image:     consumer.Image,
		PhoneNumber: &model.PhoneNumber{
			DialCode:    data.PhoneNumber.DialCode,
			Number:      data.PhoneNumber.Number,
			CountryCode: data.PhoneNumber.CountryCode,
		},
		InstagramHandle: data.InstagramHandle,
		FacebookHandle:  data.FacebookHandle,
		CreatedAt:       time.Now().UTC().Format(time.RFC3339),
		UpdatedAt:       time.Now().UTC().Format(time.RFC3339),
		Token:           _token,
	}, nil
}
