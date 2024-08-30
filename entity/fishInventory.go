package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type FishInventoryEntity struct {
	Id              primitive.ObjectID `json:"id" bson:"_id"`
	SpeciesName     string             `json:"speciesName" bson:"speciesName"`
	SellerPrice     float64            `json:"sellerPrice" bson:"sellerPrice"`
	BuyerPrice      float64            `json:"buyerPrice" bson:"buyerPrice"`
	ConsumerPrice   float64            `json:"consumerPrice" bson:"consumerPrice"`
	QuantityInStock float64            `json:"quantityInStock" bson:"quantityInStock"`
	Image           string             `json:"image" bson:"image"`
	IsHide          bool               `json:"isHide" bson:"isHide"`
	CreatedBy       CreatedBy          `json:"createdBy" bson:"createdBy"`
	CreatedAt       time.Time          `json:"cresatedAt" bson:"createdAt"`
	UpdatedAt       time.Time          `json:"updatedAt" bson:"updatedAt"`
}

type CreatedBy struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Type string             `json:"type" bson:"type"`
}
