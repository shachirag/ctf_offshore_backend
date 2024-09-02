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
	DeliveryStatus    *DeliveryStatus    `json:"deliveryStatus,omitempty" bson:"deliveryStatus,omitempty"`
}

type DeliveryStatus struct {
	DeliveryBy       DeliveryBy `json:"deliveryBy" bson:"deliveryBy"`
	Status           string     `json:"status" bson:"status"`
	DeliveryDateTime time.Time  `json:"deliveryDateTime" bson:"deliveryDateTime"`
}

type DeliveryBy struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Type string             `json:"type" bson:"type"`
}
