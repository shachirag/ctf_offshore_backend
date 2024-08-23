package delieveryboy

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

func TrackInfoPersonChangePassword(ctx context.Context, db *database.DB, id string, role string, input model.ChangePasswordRequestInput) (*model.Response, error) {
	var (
		adminColl = db.GetCollection("admin")
		buyerColl = db.GetCollection("buyer")
	)

	trackInfoPersonObjID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, gqlerror.Errorf("Invalid trackInfoPersonObjID Id")
	}

	filter := bson.M{
		"_id": trackInfoPersonObjID,
	}

	var currentPassword string

	if role == "admin" || role == "subadmin" {

		result := adminColl.FindOne(ctx, filter)
		if result.Err() != nil {
			if result.Err() == mongo.ErrNoDocuments {
				return nil, gqlerror.Errorf("Admin not found")
			}
			return nil, gqlerror.Errorf("Error finding admin")
		}

		var admin entity.AdminEntity
		err = result.Decode(&admin)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to decode admin")
		}

		currentPassword = admin.Password
	} else if role == "buyer" {

		result := buyerColl.FindOne(ctx, filter)
		if result.Err() != nil {
			if result.Err() == mongo.ErrNoDocuments {
				return nil, gqlerror.Errorf("Buyer not found")
			}
			return nil, gqlerror.Errorf("Error finding buyer")
		}

		var buyer entity.BuyerEntity
		err = result.Decode(&buyer)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to decode buyer")
		}

		currentPassword = buyer.PersonalInfo.Password
	} else {
		return nil, gqlerror.Errorf("Invalid role specified")
	}

	if input.CurrentPassword != "" {
		err := bcrypt.CompareHashAndPassword([]byte(currentPassword), []byte(input.CurrentPassword))
		if err != nil {
			return nil, gqlerror.Errorf("Current Password is Incorrect")
		}
	}

	hashedNewPassword, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to hash new password")
	}

	var update bson.M
	if role == "admin" || role == "subadmin" {
		update = bson.M{
			"$set": bson.M{
				"password": string(hashedNewPassword),
			},
		}
		_, err = adminColl.UpdateOne(ctx, filter, update)
	} else if role == "buyer" {
		update = bson.M{
			"$set": bson.M{
				"personalInfo.password": string(hashedNewPassword),
			},
		}
		_, err = buyerColl.UpdateOne(ctx, filter, update)
	}

	if err != nil {
		return nil, gqlerror.Errorf("Failed to update password: " + err.Error())
	}

	return &model.Response{
		Message: "Password Changed Successfully",
	}, nil
}
