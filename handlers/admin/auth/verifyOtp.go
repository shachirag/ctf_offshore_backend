package auth

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"strings"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func VerifyOtpForResetPassword(ctx context.Context, db *database.DB, input model.VerifyOtpForResetPasswordRequestInput) (*model.Response, error) {
	var (
		otpColl = db.GetCollection("otp")
		otpData entity.OtpEntity
		admin   entity.AdminEntity
	)

	if input.Otp == "" {
		return nil, gqlerror.Errorf("OTP is required")
	}

	smallEmail := strings.ToLower(input.Email)

	filter := bson.M{
		"email":     smallEmail,
		"isDeleted": false,
	}

	err := db.GetCollection("admin").FindOne(ctx, filter).Decode(&admin)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("admin not found")
		}
		return nil, gqlerror.Errorf("Internal server error while fetching the admin.")
	}

	err = otpColl.FindOne(ctx, bson.M{"email": smallEmail}, options.FindOne().SetSort(bson.M{"createdAt": -1})).Decode(&otpData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("Invalid OTP")
		}
		return nil, gqlerror.Errorf("Internal server error while fetching OTP: " + err.Error())
	}

	if input.Otp != otpData.Otp {
		return nil, gqlerror.Errorf("OTP does not match")
	}

	return &model.Response{
		Message: "Otp Verified Successfully",
	}, nil
}
