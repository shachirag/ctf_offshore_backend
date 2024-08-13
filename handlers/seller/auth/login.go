package auth

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"os"
	"strings"
	"time"

	jtoken "github.com/golang-jwt/jwt/v4"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

func LoginSeller(ctx context.Context, db *database.DB, input model.SellerLoginRequestInput) (*model.SellerLoginResponse, error) {
	sellerColl := db.GetCollection("seller")

	smallEmail := strings.ToLower(input.Email)

	filter := bson.M{
		"signUpInfo.email": smallEmail,
		"isDeleted":        false,
	}

	var seller entity.SellerEntity
	err := sellerColl.FindOne(ctx, filter).Decode(&seller)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("Invalid credentials")
		}
		return nil, gqlerror.Errorf("Error occurred while fetching seller: " + err.Error())
	}

	err = bcrypt.CompareHashAndPassword([]byte(seller.SignUpInfo.Password), []byte(strings.TrimSpace(input.Password)))
	if err != nil {
		return nil, gqlerror.Errorf("Invalid credentials")
	}

	secret := os.Getenv("JWT_SECRET_KEY")
	if secret == "" {
		return nil, gqlerror.Errorf("JWT secret key not found.")
	}

	claims := jtoken.MapClaims{
		"Id":    seller.Id,
		"email": seller.SignUpInfo.Email,
		"role":  "seller",
		"exp":   time.Now().Add(6 * 30 * 24 * time.Hour).Unix(),
	}

	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(secret))
	if err != nil {
		return nil, gqlerror.Errorf("Failed to generate JWT token: " + err.Error())
	}

	return &model.SellerLoginResponse{
		ID: seller.Id.Hex(),
		SignUpInfo: &model.LoginSignupInfo{
			Name:  seller.SignUpInfo.Name,
			Email: seller.SignUpInfo.Email,
			PhoneNumber: &model.PhoneNumber{
				DialCode:    seller.SignUpInfo.PhoneNumber.DialCode,
				CountryCode: seller.SignUpInfo.PhoneNumber.CountryCode,
				Number:      seller.SignUpInfo.PhoneNumber.Number,
			},
		},
		CompanyInfo: &model.LoginCompanyInfo{
			Name:                 seller.CompanyInfo.Name,
			Website:              seller.CompanyInfo.Website,
			State:                seller.CompanyInfo.State,
			Ein:                  seller.CompanyInfo.EIN,
			StateLicenseNumber:   seller.CompanyInfo.StateLicenseNumber,
			FederalLicenseNumber: seller.CompanyInfo.FederalLicenseNumber,
			Species:              seller.CompanyInfo.Species,
			Logo:                 seller.CompanyInfo.Logo,
		},
		PersonalInfo: &model.LoginPersonalInfo{
			Address:     seller.PersonalInfo.Address,
			Bio:         seller.PersonalInfo.Bio,
			Image:       seller.PersonalInfo.Image,
			ZipCode:     seller.PersonalInfo.ZipCode,
			TownCity:    seller.PersonalInfo.TownCity,
			SellerState: seller.PersonalInfo.State,
		},
		Token:  signedToken,
		Status: seller.Status,
	}, nil
}
