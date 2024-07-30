package subadmin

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

func GetSubadmin(ctx context.Context, db *database.DB, subadminId string) (*model.Subadmin, error) {
	var subadmin entity.AdminEntity

	subadminObjID, err := primitive.ObjectIDFromHex(subadminId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid fishInvesubadminntory Id")
	}

	subadminColl := db.GetCollection("admin")

	err = subadminColl.FindOne(ctx, bson.M{"_id": subadminObjID}).Decode(&subadmin)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("fishInventory not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch fishInventory")
	}

	return &model.Subadmin{
		ID:        subadmin.Id.Hex(),
		FirstName: subadmin.FirstName,
		LastName:  subadmin.LastName,
		Email:     subadmin.Email,
		Image:     subadmin.Image,
		CreatedAt: subadmin.CreatedAt.Format("01/02/2006 15:04:05"),
	}, nil
}
