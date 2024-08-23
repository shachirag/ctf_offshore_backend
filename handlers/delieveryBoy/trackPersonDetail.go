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
)

func TrackInfoPersonDetail(ctx context.Context, db *database.DB, id string, role string) (*model.TrackInfoPersonLoginResponse, error) {
	var (
		admin entity.AdminEntity
		buyer entity.BuyerEntity
	)

	trackInfoPersonObjID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, gqlerror.Errorf("Invalid trackInfoPersonObjID Id")
	}

	filter := bson.M{
		"_id": trackInfoPersonObjID,
	}

	if role == "admin" || role == "subadmin" {
		adminColl := db.GetCollection("admin")
		err = adminColl.FindOne(ctx, filter).Decode(&admin)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return nil, gqlerror.Errorf("Admin not found")
			}
			return nil, gqlerror.Errorf("Failed to fetch admin: " + err.Error())
		}

		if admin.IsDeleted {
			return nil, gqlerror.Errorf("Your Accounted Deleted By Administrator")
		}

		return &model.TrackInfoPersonLoginResponse{
			ID:        admin.Id.Hex(),
			FirstName: admin.FirstName,
			LastName:  admin.LastName,
			Email:     admin.Email,
			Image:     admin.Image,
			Role:      admin.Role,
			Token:     "",
		}, nil
	} else if role == "buyer" {
		buyerColl := db.GetCollection("buyer")
		err = buyerColl.FindOne(ctx, filter).Decode(&buyer)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return nil, gqlerror.Errorf("Buyer not found")
			}
			return nil, gqlerror.Errorf("Failed to fetch buyer: " + err.Error())
		}

		return &model.TrackInfoPersonLoginResponse{
			ID:        buyer.Id.Hex(),
			FirstName: buyer.PersonalInfo.Name,
			Email:     buyer.PersonalInfo.Email,
			Image:     buyer.PersonalInfo.Image,
			Role:      "buyer",
			Token:     "",
		}, nil
	}

	return nil, gqlerror.Errorf("Invalid role specified")
}
