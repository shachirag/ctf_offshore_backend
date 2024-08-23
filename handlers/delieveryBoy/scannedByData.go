package delieveryboy

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func ScannedBy(ctx context.Context, db *database.DB, data model.ScannedByRequestInput) (*model.Response, error) {
	var (
		trackInfoColl = db.GetCollection("trackInfo")
		trackInfo     entity.TrackInfoEntity
	)

	trackInfoPersonObjID, err := primitive.ObjectIDFromHex(data.TrackInfoPersonID)
	if err != nil {
		return nil, gqlerror.Errorf("invalid trackInfoPersonObjID Id")
	}

	id := primitive.NewObjectID()

	trackInfo = entity.TrackInfoEntity{
		Id: id,
		Location: entity.Location{
			Coordinates: []float64{data.Longitude, data.Latitude},
			Type:        "Point",
			Address:     data.Address,
		},
		TagNumber:         data.CatchTagNumber,
		TrackInfoPersonId: trackInfoPersonObjID,
		FirstName:         data.FirstName,
		LastName:          data.LastName,
		CreatedAt:         time.Now().UTC(),
		UpdatedAt:         time.Now().UTC(),
	}

	_, err = trackInfoColl.InsertOne(ctx, trackInfo)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to insert trackInfo")
	}

	return &model.Response{
		Message: "Track Info added Successfully",
	}, nil
}
