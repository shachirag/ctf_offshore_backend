package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CartEntity struct {
	Id            primitive.ObjectID `json:"id" bson:"_id"`
	FishSpeciesId primitive.ObjectID `json:"fishSpeciesId" bson:"fishSpeciesId"`
	BuyerId       primitive.ObjectID `json:"buyerId" bson:"buyerId"`
	CatchId       primitive.ObjectID `json:"catchId" bson:"catchId"`
	FishWeight    float64            `json:"fishWeight" bson:"fishWeight"`
	CreatedAt     time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt     time.Time          `json:"updatedAt" bson:"updatedAt"`
}
