package subadmin

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/graph/model"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func DeleteSubadmin(ctx context.Context, db *database.DB, subadminId string) (*model.Response, error) {
	var (
		catchColl = db.GetCollection("admin")
	)

	subadminObjId, err := primitive.ObjectIDFromHex(subadminId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid subadmin Id")
	}

	filter := bson.M{"_id": subadminObjId}

	update := bson.M{
		"$set": bson.M{
			"isDeleted": true,
			"updatedAt": time.Now().UTC(),
		},
	}

	updateRes, err := catchColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to delete subadmin")
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("No subadmin found")
	}

	return &model.Response{
		Message: "Deleted Successfully",
	}, nil
}
