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

func ConsumerVerifyOtpForResetPassword(ctx context.Context, db *database.DB, input model.VerifyOtpForResetPasswordRequestInput) (*model.Response, error) {
	var (
		otpColl  = db.GetCollection("otp")
		otpData  entity.OtpEntity
		consumer entity.ConsumerEntity
	)

	if input.Otp == "" {
		return nil, gqlerror.Errorf("OTP is required")
	}

	smallEmail := strings.ToLower(input.Email)

	filter := bson.M{
		"email":     smallEmail,
	}

	err := db.GetCollection("consumer").FindOne(ctx, filter).Decode(&consumer)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("consumer not found")
		}
		return nil, gqlerror.Errorf("Internal server error while fetching the consumer.")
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
