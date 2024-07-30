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

func LoginBuyer(ctx context.Context, db *database.DB, input model.BuyerLoginRequestInput) (*model.BuyerLoginResponse, error) {
	buyerColl := db.GetCollection("buyer")

	smallEmail := strings.ToLower(input.Email)

	filter := bson.M{"personalInfo.email": smallEmail}

	var buyer entity.BuyerEntity
	err := buyerColl.FindOne(ctx, filter).Decode(&buyer)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("Invalid credentials")
		}
		return nil, gqlerror.Errorf("Error occurred while fetching seller: " + err.Error())
	}

	err = bcrypt.CompareHashAndPassword([]byte(buyer.PersonalInfo.Password), []byte(strings.TrimSpace(input.Password)))
	if err != nil {
		return nil, gqlerror.Errorf("Invalid credentials")
	}

	secret := os.Getenv("JWT_SECRET_KEY")
	if secret == "" {
		return nil, gqlerror.Errorf("JWT secret key not found.")
	}

	claims := jtoken.MapClaims{
		"Id":    buyer.Id,
		"email": buyer.PersonalInfo.Email,
		"role":  "buyer",
		"exp":   time.Now().Add(6 * 30 * 24 * time.Hour).Unix(),
	}

	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(secret))
	if err != nil {
		return nil, gqlerror.Errorf("Failed to generate JWT token: " + err.Error())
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
			Ss:    buyer.PersonalInfo.SS,
		},
		CompanyInfo: &model.BuyerCompanyInfo{
			Name:        buyer.CompanyInfo.Name,
			Website:     buyer.CompanyInfo.Website,
			Species:     buyer.CompanyInfo.Species,
			Certificate: buyer.CompanyInfo.TaxExemptCertificate,
			Logo:        buyer.CompanyInfo.Logo,
		},
		Token: signedToken,
	}, nil
}
