package delieveryboy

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

func TrackInfoPersonForgotPassword(ctx context.Context, db *database.DB, sesClient *ses.Client, data model.ForgotPasswordRequestInput) (*model.Response, error) {
	var (
		buyerColl = db.GetCollection("buyer")
		adminColl = db.GetCollection("admin")
		otpColl   = db.GetCollection("otp")
		buyer     entity.BuyerEntity
		admin     entity.AdminEntity
		role      string
	)

	smallEmail := strings.ToLower(data.Email)

	buyerFilter := bson.M{"personalInfo.email": smallEmail}

	err := buyerColl.FindOne(ctx, buyerFilter).Decode(&buyer)
	if err == mongo.ErrNoDocuments {
		adminFilter := bson.M{"email": smallEmail, "isDeleted": false}
		err = adminColl.FindOne(ctx, adminFilter).Decode(&admin)
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("No Admin Found")
		} else if err != nil {
			return nil, gqlerror.Errorf("Internal server error, while getting the admin: " + err.Error())
		}
		role = admin.Role
	} else if err != nil {
		return nil, gqlerror.Errorf("Internal server error, while getting the user: " + err.Error())
	} else {
		role = "buyer"
	}

	if admin.IsDeleted {
		return nil, gqlerror.Errorf("Your account is deleted by administrator")
	}

	otp := utils.Generate6DigitOtp()
	// otp := "111111"

	otpData := entity.OtpEntity{
		Id:        primitive.NewObjectID(),
		Otp:       otp,
		Email:     data.Email,
		CreatedAt: time.Now().UTC(),
	}

	_, err = otpColl.InsertOne(ctx, otpData)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to store otp")
	}

	var name string
	if role == "buyer" {
		name = buyer.PersonalInfo.Name
	} else {
		name = admin.FirstName + " " + admin.LastName
	}

	_, err = utils.SendEmail(sesClient, admin.Email, otp, name)
	if err != nil {
		return nil, gqlerror.Errorf("Internal server error while sending the email")
	}

	return &model.Response{
		Message: "Successfully sent 6-digit OTP.",
	}, nil
}
