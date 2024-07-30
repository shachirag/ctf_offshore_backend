package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type BuyerEntity struct {
	Id           primitive.ObjectID `json:"id" bson:"_id"`
	CompanyInfo  BuyerCompanyInfo   `json:"companyInfo" bson:"companyInfo"`
	PersonalInfo BuyerPersonalInfo  `json:"personalInfo" bson:"personalInfo"`
	CreatedAt    time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt    time.Time          `json:"updatedAt" bson:"updatedAt"`
}

type BuyerCompanyInfo struct {
	Logo                 *string  `json:"logo,omitempty" bson:"logo,omitempty"`
	Name                 string   `json:"name" bson:"name"`
	Ein                  string   `json:"ein" bson:"ein"`
	Website              *string  `json:"website,omitempty" bson:"website,omitempty"`
	TaxExemptCertificate *string  `json:"taxExemptCertificate,omitempty" bson:"taxExemptCertificate,omitempty"`
	Species              []string `json:"species" bson:"species"`
}

type BuyerPersonalInfo struct {
	Name        string      `json:"name" bson:"name"`
	Email       string      `json:"email" bson:"email"`
	Address     string      `json:"address" bson:"address"`
	PhoneNumber PhoneNumber `json:"phoneNumber" bson:"phoneNumber"`
	Role        string      `json:"role" bson:"role"`
	Password    string      `json:"password" bson:"password"`
	Image       string      `json:"image" bson:"image"`
	SS          string      `json:"ss" bson:"ss"`
}
