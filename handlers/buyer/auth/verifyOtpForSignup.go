package auth

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	jtoken "github.com/golang-jwt/jwt/v4"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

func BuyerVerifyOtpForSignup(ctx context.Context, db *database.DB, data model.BuyerVerifyOtpForSignUpRequestInput) (*model.BuyerLoginResponse, error) {
	var (
		otpColl   = db.GetCollection("otp")
		buyerColl = db.GetCollection("buyer")
		otpData   entity.OtpEntity
		buyer     entity.BuyerEntity
	)

	if data.Otp == "" {
		return nil, gqlerror.Errorf("Otp is required")
	}

	smallEmail := strings.ToLower(data.PersonalInfoReq.Email)

	otpFilter := bson.M{"email": smallEmail}

	err := otpColl.FindOne(ctx, otpFilter, options.FindOne().SetSort(bson.M{"createdAt": -1})).Decode(&otpData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("Invalid Otp")
		}

		return nil, gqlerror.Errorf("Internal Server Error")
	}

	if data.Otp != otpData.Otp {
		return nil, gqlerror.Errorf("Invalid Otp")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(data.PersonalInfoReq.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to hash password")
	}

	filter := bson.M{
		"personalInfo.email": strings.ToLower(data.PersonalInfoReq.Email),
	}

	exists, err := buyerColl.CountDocuments(ctx, filter)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to count buyers")
	}

	if exists > 0 {
		return nil, gqlerror.Errorf("Email is already in use")
	}

	id := primitive.NewObjectID()

	var logoURL string
	if data.CompanyInfoReq.Logo != nil {
		logoFile := data.CompanyInfoReq.Logo.File
		fileHeader := data.CompanyInfoReq.Logo.Filename

		fileExtension := filepath.Ext(fileHeader)
		logoFileName := fmt.Sprintf("comapny/%v-logo%v", id.Hex(), fileExtension)

		logoURL, err = utils.UploadToS3(logoFileName, logoFile)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to upload logo")
		}
	}

	var certificateURL string
	if data.CompanyInfoReq.Certificate != nil {
		certificateFile := data.CompanyInfoReq.Certificate.File
		fileHeader := data.CompanyInfoReq.Certificate.Filename

		fileExtension := filepath.Ext(fileHeader)

		certificateFileName := fmt.Sprintf("certificate/%v%v", id.Hex(), fileExtension)

		certificateURL, err = utils.UploadToS3(certificateFileName, certificateFile)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to upload certificate")
		}
	}

	buyer = entity.BuyerEntity{
		Id: id,
		PersonalInfo: entity.BuyerPersonalInfo{
			Name:    data.PersonalInfoReq.Name,
			Email:   data.PersonalInfoReq.Email,
			Address: data.PersonalInfoReq.Address,
			PhoneNumber: entity.PhoneNumber{
				DialCode:    data.PersonalInfoReq.PhoneNumber.DialCode,
				CountryCode: data.PersonalInfoReq.PhoneNumber.CountryCode,
				Number:      data.PersonalInfoReq.PhoneNumber.Number,
			},
			Password: string(hashedPassword),
			Role:     data.PersonalInfoReq.Role,
			SS:       data.PersonalInfoReq.Ss,
		},
		CompanyInfo: entity.BuyerCompanyInfo{
			Name:                 data.CompanyInfoReq.Name,
			Website:              data.CompanyInfoReq.Website,
			Species:              data.CompanyInfoReq.Species,
			Ein:                  data.PersonalInfoReq.Ein,
			TaxExemptCertificate: &certificateURL,
			Logo:                 &logoURL,
		},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	_, err = buyerColl.InsertOne(ctx, buyer)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to insert buyer")
	}

	_secret := os.Getenv("JWT_SECRET_KEY")

	month := (time.Hour * 24) * 30
	claims := jtoken.MapClaims{
		"Id":    buyer.Id,
		"email": smallEmail,
		"role":  "buyer",
		"exp":   time.Now().Add(month * 6).Unix(),
	}

	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	_token, err := token.SignedString([]byte(_secret))
	if err != nil {
		return nil, gqlerror.Errorf("Token is not valid")
	}

	return &model.BuyerLoginResponse{
		ID: buyer.Id.Hex(),
		PersonalInfo: &model.BuyerPersonalInfo{
			Name:    buyer.PersonalInfo.Name,
			Email:   buyer.PersonalInfo.Email,
			Address: buyer.PersonalInfo.Address,
			PhoneNumber: &model.PhoneNumber{
				DialCode:    buyer.PersonalInfo.PhoneNumber.DialCode,
				CountryCode: buyer.PersonalInfo.PhoneNumber.CountryCode,
				Number:      buyer.PersonalInfo.PhoneNumber.Number,
			},
			Ein:   buyer.CompanyInfo.Ein,
			Image: buyer.PersonalInfo.Image,
			Role:  buyer.PersonalInfo.Role,
		},
		CompanyInfo: &model.BuyerCompanyInfo{
			Name:        buyer.CompanyInfo.Name,
			Website:     buyer.CompanyInfo.Website,
			Species:     buyer.CompanyInfo.Species,
			Certificate: buyer.CompanyInfo.TaxExemptCertificate,
			Logo:        buyer.CompanyInfo.Logo,
		},
		Token: _token,
	}, nil
}
