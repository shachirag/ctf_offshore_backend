package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type OrderEntity struct {
	Id                primitive.ObjectID `json:"id" bson:"_id"`
	OrderId           string             `json:"orderId" bson:"orderId"`
	Status            string             `json:"status" bson:"status"`
	Buyer             Buyer              `json:"buyer" bson:"buyer"`
	Items             []Item             `json:"items" bson:"items"`
	CompletedBy       *ApprovedBy        `json:"completedBy,omitempty" bson:"completedBy,omitempty"`
	OrderPrice        OrderPrice         `json:"orderPrice" bson:"orderPrice"`
	OrderCompleted    *time.Time         `json:"orderCompleted,omitempty" bson:"orderCompleted,omitempty"`
	DeliveryDate      time.Time          `json:"deliveryDate" bson:"deliveryDate"`
	DeliveryStartTime time.Time          `json:"deliveryStartTime" bson:"deliveryStartTime"`
	DeliveryEndTime   time.Time          `json:"deliveryEndTime" bson:"deliveryEndTime"`
	CreatedAt         time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt         time.Time          `json:"updatedAt" bson:"updatedAt"`
}

type Item struct {
	Id          primitive.ObjectID `json:"id" bson:"id"`
	Image       string             `json:"image" bson:"image"`
	Name        string             `json:"name" bson:"name"`
	Price       float64            `json:"price" bson:"price"`
	PricePerLbs float64            `json:"pricePerLbs" bson:"pricePerLbs"`
	CatchId     primitive.ObjectID `json:"catchId" bson:"catchId"`
	Weight      float64            `json:"weight" bson:"weight"`
	TagNumber   string             `json:"tagNumber" bson:"tagNumber"`
}

type Buyer struct {
	Id      primitive.ObjectID `json:"id" bson:"id"`
	Name    string             `json:"name" bson:"name"`
	Address string             `json:"address" bson:"address"`
	Image   string             `json:"image" bson:"image"`
}

type OrderPrice struct {
	TotalPrice float64 `json:"totalPrice" bson:"totalPrice"`
}
