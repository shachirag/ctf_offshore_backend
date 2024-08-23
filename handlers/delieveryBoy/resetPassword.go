package delieveryboy

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"
	"strings"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func TrackInfoPersonResetPassword(ctx context.Context, db *database.DB, data model.ResetPasswordRequestInput) (*model.Response, error) {
	var (
		buyerColl = db.GetCollection("buyer")
		adminColl = db.GetCollection("admin")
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
			return nil, gqlerror.Errorf("No admin found")
		} else if err != nil {
			return nil, gqlerror.Errorf("Internal server error, while getting the subadmin: " + err.Error())
		}
		role = admin.Role
	} else if err != nil {
		return nil, gqlerror.Errorf("Internal server error, while getting the customer: " + err.Error())
	} else {
		role = "buyer"
	}

	hashedPassword, err := utils.HashPassword(data.NewPassword)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to hash the password: " + err.Error())
	}

	var updateResult *mongo.UpdateResult
	var updateErr error
	if role == "buyer" {
		updateResult, updateErr = buyerColl.UpdateOne(ctx, bson.M{"_id": buyer.Id}, bson.M{"$set": bson.M{"personalInfo.password": hashedPassword}})
	} else {
		updateResult, updateErr = adminColl.UpdateOne(ctx, bson.M{"_id": admin.Id}, bson.M{"$set": bson.M{"password": hashedPassword}})
	}

	if updateErr != nil {
		return nil, gqlerror.Errorf("Failed to update password in the database: " + updateErr.Error())
	}

	if updateResult.ModifiedCount == 0 {
		return nil, gqlerror.Errorf("Password update failed: No documents were modified.")
	}

	return &model.Response{
		Message: "Password updated successfully after OTP verification",
	}, nil
}
