package delieveryboy

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func TrackInfo(ctx context.Context, db *database.DB, tagNumber string) ([]*model.TrackInfoResponse, error) {
	var (
		trackInfoColl = db.GetCollection("trackInfo")
	)

	filter := bson.M{
		"tagNumber": tagNumber,
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := trackInfoColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch trackInfomations")
	}
	defer cursor.Close(ctx)

	var trackInfoData []*model.TrackInfoResponse
	for cursor.Next(ctx) {
		var trackInfo entity.TrackInfoEntity
		if err := cursor.Decode(&trackInfo); err != nil {
			return nil, gqlerror.Errorf("Failed to deocde trackInfomations")
		}

		var deliveryStatus string
		var deliveryDateTime string
		if trackInfo.DeliveryStatus != nil {
			deliveryStatus = trackInfo.DeliveryStatus.Status
			deliveryDateTime = trackInfo.DeliveryStatus.DeliveryDateTime.Format(time.RFC3339)
		}

		trackInfoData = append(trackInfoData, &model.TrackInfoResponse{
			ID:         trackInfo.Id.Hex(),
			FirstName:  trackInfo.FirstName,
			LastName:   trackInfo.LastName,
			Address:    trackInfo.Location.Address,
			Longitude:  trackInfo.Location.Coordinates[0],
			Latitude:   trackInfo.Location.Coordinates[1],
			StatusNote: trackInfo.StatusNote,
			CreatedAt:  trackInfo.CreatedAt.Format(time.RFC3339),
			DeliveryStatus: &model.DeliveryStatus{
				Status:           deliveryStatus,
				DeliveryDateTime: deliveryDateTime,
			},
		})

	}

	if len(trackInfoData) == 0 {
		return []*model.TrackInfoResponse{}, nil
	}

	return trackInfoData, nil

}
