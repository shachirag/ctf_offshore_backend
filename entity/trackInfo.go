package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TrackInfoEntity struct {
	Id                primitive.ObjectID `json:"id" bson:"_id"`
	FirstName         string             `json:"firstName" bson:"firstName"`
	TrackInfoPersonId primitive.ObjectID `json:"trackInfoPersonId" bson:"trackInfoPersonId"`
	LastName          string             `json:"lastName" bson:"lastName"`
	Location          Location           `json:"location" bson:"location"`
	TagNumber         string             `json:"tagNumber" bson:"tagNumber"`
	StatusNote        *string            `json:"statusNote,omitempty" bson:"statusNote,omitempty"`
	CreatedAt         time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt         time.Time          `json:"updatedAt" bson:"updatedAt"`
}
