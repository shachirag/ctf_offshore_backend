package delieveryboy

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func AddStatusNote(ctx context.Context, db *database.DB, id string, statusNote string) (*model.Response, error) {
	var (
		trackInfoColl = db.GetCollection("trackInfo")
	)

	trackInfoPersonObjID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, gqlerror.Errorf("invalid trackInfoPersonObjID Id")
	}

	filter := bson.M{
		"trackInfoPersonId": trackInfoPersonObjID,
	}

	update := bson.M{
		"$set": bson.M{
			"statusNote": statusNote,
		},
	}

	opts := options.FindOneAndUpdate().SetSort(bson.D{{Key: "createdAt", Value: -1}})
	err = trackInfoColl.FindOneAndUpdate(ctx, filter, update, opts).Err()
	if err != nil {
		return nil, gqlerror.Errorf("Failed to update status note: " + err.Error())
	}

	return &model.Response{
		Message: "Status Note added Successfully",
	}, nil
}
