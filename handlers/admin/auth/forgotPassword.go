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

func ForgotPassword(ctx context.Context, db *database.DB, sesClient *ses.Client, input model.ForgotPasswordRequestInput) (*model.Response, error) {
	var (
		adminColl = db.GetCollection("admin")
		otpColl   = db.GetCollection("otp")
		admin     entity.AdminEntity
	)

	// serverTime := time.Now().UTC()
	// ist, err := time.LoadLocation("Asia/Kolkata")
	// if err != nil {
	// 	return nil, gqlerror.Errorf("Failed to load IST location: %s", err)
	// }
	// istTime := serverTime.In(ist)

	// fmt.Println(istTime.Format("01/02/2006 15:04"))

	smallEmail := strings.ToLower(input.Email)

	filter := bson.M{
		"email":     smallEmail,
		"isDeleted": false,
	}

	err := adminColl.FindOne(ctx, filter).Decode(&admin)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("admin not found")
		}
		return nil, gqlerror.Errorf("Internal server error while fetching the admin.")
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

	_, err = utils.SendEmail(sesClient, admin.Email, otp, admin.FirstName+" "+admin.LastName)
	if err != nil {
		return nil, gqlerror.Errorf("Internal server error while sending the email")
	}

	return &model.Response{
		Message: "Otp Sent Successfully",
	}, nil
}
