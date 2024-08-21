package entity

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type AdminEarningsEntity struct {
	Id            primitive.ObjectID `json:"id" bson:"_id"`
	TotalEarnings float64            `json:"totalEarnings" bson:"totalEarnings"`
}
