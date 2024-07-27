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

func BuyerForgotPassword(ctx context.Context, db *database.DB, sesClient *ses.Client, input model.ForgotPasswordRequestInput) (*model.Response, error) {
	var (
		buyerColl = db.GetCollection("buyer")
		otpColl   = db.GetCollection("otp")
		buyer     entity.BuyerEntity
	)

	smallEmail := strings.ToLower(input.Email)

	filter := bson.M{"personalInfo.email": smallEmail}

	err := buyerColl.FindOne(ctx, filter).Decode(&buyer)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("buyer not found")
		}
		return nil, gqlerror.Errorf("Internal server error while fetching the buyer.")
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

	_, err = utils.SendEmail(sesClient, buyer.PersonalInfo.Email, otp, buyer.PersonalInfo.Name)
	if err != nil {
		return nil, gqlerror.Errorf("Internal server error while sending the email")
	}

	return &model.Response{
		Message: "Otp Sent Successfully",
	}, nil
}
