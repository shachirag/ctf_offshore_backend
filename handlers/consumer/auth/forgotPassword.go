package auth

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func ConsumerForgotPassword(ctx context.Context, db *database.DB, sesClient *ses.Client, input model.ForgotPasswordRequestInput) (*model.Response, error) {
	var (
		consumerColl = db.GetCollection("consumer")
		otpColl      = db.GetCollection("otp")
		consumer     entity.ConsumerEntity
	)

	smallEmail := strings.ToLower(input.Email)

	filter := bson.M{
		"email": smallEmail,
	}

	err := consumerColl.FindOne(ctx, filter).Decode(&consumer)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("consumer not found")
		}
		return nil, gqlerror.Errorf("Internal server error while fetching the consumer.")
	}

	otp := utils.Generate6DigitOtp()

	otpData := entity.OtpEntity{
		Id:        primitive.NewObjectID(),
		Otp:       otp,
		Email:     smallEmail,
		CreatedAt: time.Now().UTC(),
	}

	_, err = otpColl.InsertOne(ctx, otpData)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to store OTP in the database")
	}

	_, err = utils.SendEmail(sesClient, consumer.Email, otp, consumer.FirstName+" "+consumer.LastName)
	if err != nil {
		return nil, gqlerror.Errorf("Internal server error while sending the email")
	}

	return &model.Response{
		Message: "Otp Sent Successfully",
	}, nil
}
