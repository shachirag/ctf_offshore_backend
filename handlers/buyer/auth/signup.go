package auth

// import (
// 	"context"
// 	"ctfOffShore/database"
// 	"ctfOffShore/entity"
// 	"ctfOffShore/graph/model"
// 	"ctfOffShore/utils"
// 	"strings"
// 	"time"

// 	"github.com/aws/aws-sdk-go-v2/service/ses"
// 	"github.com/vektah/gqlparser/v2/gqlerror"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// )

// func BuyerSignup(ctx context.Context, db *database.DB, sesClient *ses.Client, data model.SignUpRequestInput) (*model.Response, error) {
// 	var (
// 		otpColl   = db.GetCollection("otp")
// 		buyerColl = db.GetCollection("buyer")
// 	)

// 	smallEmail := strings.ToLower(data.Email)

// 	filter := bson.M{
// 		"personalInfo.email": smallEmail,
// 	}

// 	exists, err := buyerColl.CountDocuments(ctx, filter)
// 	if err != nil {
// 		return nil, gqlerror.Errorf("database error: " + err.Error())
// 	}

// 	if exists > 0 {
// 		return nil, gqlerror.Errorf("Email is already in use.")
// 	}

// 	id := primitive.NewObjectID()

// 	otp := utils.Generate6DigitOtp()
// 	otpData := entity.OtpEntity{
// 		Id:        id,
// 		Otp:       otp,
// 		Email:     smallEmail,
// 		CreatedAt: time.Now().UTC(),
// 	}

// 	_, err = otpColl.InsertOne(ctx, otpData)
// 	if err != nil {
// 		return nil, gqlerror.Errorf("Failed to insert otp")
// 	}

// 	_, err = utils.SendSignupEmail(sesClient, data.Email, otp, "Buyer")
// 	if err != nil {
// 		return nil, gqlerror.Errorf("Error sending OTP to email: " + err.Error())
// 	}

// 	return &model.Response{
// 		Message: "Otp Sent Successfully",
// 	}, nil
// }


// buyerSignup(input: SignUpRequestInput!): Response!