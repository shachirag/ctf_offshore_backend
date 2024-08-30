package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CatchEntity struct {
	Id                  primitive.ObjectID `json:"id" bson:"_id"`
	Images              []string           `json:"images" bson:"images"`
	Location            Location           `json:"location" bson:"location"`
	SellerPricePerLbs   float64            `json:"sellerPricePerLbs" bson:"sellerPricePerLbs"`
	BuyerPricePerLbs    float64            `json:"buyerPricePerLbs" bson:"buyerPricePerLbs"`
	ConsumerPricePerLbs float64            `json:"consumerPricePerLbs" bson:"consumerPricePerLbs"`
	Species             Species            `json:"species" bson:"species"`
	Story               *string            `json:"story,omitempty" bson:"story,omitempty"`
	TagNumber           string             `json:"tagNumber" bson:"tagNumber"`
	TotalWeight         float64            `json:"totalWeight" bson:"totalWeight"`
	SellerTotalPrice    float64            `json:"sellerTotalPrice" bson:"sellerTotalPrice"`
	ConsumerTotalPrice  float64            `json:"consumerTotalPrice" bson:"consumerTotalPrice"`
	BuyerTotalPrice     float64            `json:"buyerTotalPrice" bson:"buyerTotalPrice"`
	SellerID            primitive.ObjectID `json:"sellerId" bson:"sellerId"`
	Status              string             `json:"status" bson:"status"`
	IsDeleted           bool               `json:"isDeleted" bson:"isDeleted"`
	ApprovedBy          *ApprovedBy        `json:"approvedBy,omitempty" bson:"approvedBy,omitempty"`
	PaymentStatus       string             `json:"paymentStatus" bson:"paymentStatus"`
	CreatedAt           time.Time          `json:"createdAt" bson:"createdAt"`
	DateTime            time.Time          `json:"dateTime" bson:"dateTime"`
	UpdatedAt           time.Time          `json:"updatedAt" bson:"updatedAt"`
	SellerCatch         SellerCatch        `json:"sellerCatch" bson:"sellerCatch"`
	AdminCatch          *AdminCatch        `json:"adminCatch,omitempty" bson:"adminCatch,omitempty"`
	DeliveryStatus      *DeliveryStatus    `json:"deliveryStatus,omitempty" bson:"deliveryStatus,omitempty"`
}

type SellerCatch struct {
	Images              []string  `json:"images" bson:"images"`
	Location            Location  `json:"location" bson:"location"`
	SellerPricePerLbs   float64   `json:"sellerPricePerLbs" bson:"sellerPricePerLbs"`
	BuyerPricePerLbs    float64   `json:"buyerPricePerLbs" bson:"buyerPricePerLbs"`
	ConsumerPricePerLbs float64   `json:"consumerPricePerLbs" bson:"consumerPricePerLbs"`
	Species             Species   `json:"species" bson:"species"`
	Story               *string   `json:"story,omitempty" bson:"story,omitempty"`
	TagNumber           string    `json:"tagNumber" bson:"tagNumber"`
	TotalWeight         float64   `json:"totalWeight" bson:"totalWeight"`
	SellerTotalPrice    float64   `json:"sellerTotalPrice" bson:"sellerTotalPrice"`
	BuyerTotalPrice     float64   `json:"buyerTotalPrice" bson:"buyerTotalPrice"`
	ConsumerTotalPrice  float64   `json:"consumerTotalPrice" bson:"consumerTotalPrice"`
	IsDeleted           bool      `json:"isDeleted" bson:"isDeleted"`
	CreatedAt           time.Time `json:"createdAt" bson:"createdAt"`
	DateTime            time.Time `json:"dateTime" bson:"dateTime"`
	UpdatedAt           time.Time `json:"updatedAt" bson:"updatedAt"`
}

type AdminCatch struct {
	EditedBy         EditedBy  `json:"editedBy" bson:"editedBy"`
	Images           []string  `json:"images" bson:"images"`
	Location         Location  `json:"location" bson:"location"`
	PricePerLbs      float64   `json:"sellerPricePerLbs" bson:"sellerPricePerLbs"`
	BuyerPricePerLbs float64   `json:"buyerPricePerLbs" bson:"buyerPricePerLbs"`
	Species          Species   `json:"species" bson:"species"`
	Story            *string   `json:"story,omitempty" bson:"story,omitempty"`
	TagNumber        string    `json:"tagNumber" bson:"tagNumber"`
	TotalWeight      float64   `json:"totalWeight" bson:"totalWeight"`
	TotalPrice       float64   `json:"sellerTotalPrice" bson:"sellerTotalPrice"`
	BuyerTotalPrice  float64   `json:"buyerTotalPrice" bson:"buyerTotalPrice"`
	IsDeleted        bool      `json:"isDeleted" bson:"isDeleted"`
	UpdatedAt        time.Time `json:"updatedAt" bson:"updatedAt"`
}

type EditedBy struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Type string             `json:"type" bson:"type"`
}

type DeliveryStatus struct {
	DeliveryBy        DeliveryBy `json:"deliveryBy" bson:"deliveryBy"`
	Status            string     `json:"status" bson:"status"`
	DeliveryStartTime time.Time  `json:"deliveryStartTime" bson:"deliveryStartTime"`
	DeliveryEndTime   time.Time  `json:"deliveryEndTime" bson:"deliveryEndTime"`
}

type DeliveryBy struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Type string             `json:"type" bson:"type"`
}

type ApprovedBy struct {
	Id   primitive.ObjectID `json:"id" bson:"_id"`
	Type string             `json:"type" bson:"type"`
}

type Location struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Type        string    `json:"type" bson:"type"`
	Address     string    `json:"address" bson:"address"`
}

type Species struct {
	ID   primitive.ObjectID `json:"id" bson:"id"`
	Name string             `json:"name" bson:"name"`
}
