package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type SellerEntity struct {
	Id            primitive.ObjectID `json:"id" bson:"_id"`
	RequestId     string             `json:"requestId" bson:"requestId"`
	SignUpInfo    SignUpInfo         `json:"signUpInfo" bson:"signUpInfo"`
	CompanyInfo   CompanyInfo        `json:"companyInfo" bson:"companyInfo"`
	PersonalInfo  PersonalInfo       `json:"personalInfo" bson:"personalInfo"`
	Status        string             `json:"status" bson:"status"`
	TotalEarnings float64            `json:"totalEarnings" bson:"totalEarnings"`
	ApprovedBy    *ApprovedBy        `json:"approvedBy,omitempty" bson:"approvedBy,omitempty"`
	IsDeleted     bool               `json:"isDeleted" bson:"isDeleted"`
	CreatedAt     time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt     time.Time          `json:"updatedAt" bson:"updatedAt"`
}

type PhoneNumber struct {
	DialCode    string `json:"dialCode" bson:"dialCode"`
	Number      string `json:"number" bson:"number"`
	CountryCode string `json:"countryCode" bson:"countryCode"`
}

type SignUpInfo struct {
	Name        string      `json:"name" bson:"name"`
	Email       string      `json:"email" bson:"email"`
	PhoneNumber PhoneNumber `json:"phoneNumber" bson:"phoneNumber"`
	Password    string      `json:"password" bson:"password"`
}

type CompanyInfo struct {
	Name                 *string  `json:"name,omitempty" bson:"name,omitempty"`
	Website              *string  `json:"website,omitempty" bson:"website,omitempty"`
	Species              []string `json:"species" bson:"species"`
	State                string   `json:"state" bson:"state"`
	StateLicenseNumber   *string  `json:"stateLicenseNumber,omitempty" bson:"stateLicenseNumber,omitempty"`
	FederalLicenseNumber *string  `json:"federalLicenseNumber,omitempty" bson:"federalLicenseNumber,omitempty"`
	EIN                  string   `json:"ein" bson:"ein"`
	Logo                 *string  `json:"logo,omitempty" bson:"logo,omitempty"`
}

type PersonalInfo struct {
	Address  string `json:"address" bson:"address"`
	Bio      string `json:"bio" bson:"bio"`
	Image    string `json:"image" bson:"image"`
	ZipCode  string `json:"zipCode" bson:"zipCode"`
	TownCity string `json:"townCity" bson:"townCity"`
	State    string `json:"state" bson:"state"`
}
