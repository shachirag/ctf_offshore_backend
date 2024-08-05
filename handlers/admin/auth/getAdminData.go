package auth

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetAdminData(ctx context.Context, db *database.DB, timeZone string) (*model.LoginResponse, error) {
	var admin entity.AdminEntity

	adminData, err := utils.ExtractAdminFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	filter := bson.M{
		"_id": adminData.Id,
	}

	adminColl := db.GetCollection("admin")

	err = adminColl.FindOne(ctx, filter).Decode(&admin)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("admin not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch admin")
	}

	update := bson.M{
		"$set": bson.M{
			"timeZone": timeZone,
		},
	}

	_, err = adminColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to update timezone")
	}

	return &model.LoginResponse{
		ID:        admin.Id.Hex(),
		FirstName: admin.FirstName,
		LastName:  admin.LastName,
		Email:     admin.Email,
		Image:     admin.Image,
		Role:      admin.Role,
		CreatedAt: admin.CreatedAt.Format(time.DateTime),
		UpdatedAt: admin.UpdatedAt.Format(time.DateTime),
		Token:     "",
		TimeZone:  timeZone,
	}, nil
}
