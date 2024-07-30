package auth

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetBuyerData(ctx context.Context, db *database.DB) (*model.BuyerLoginResponse, error) {
	var buyer entity.BuyerEntity

	buyerData, err := utils.ExtractBuyerFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	buyerColl := db.GetCollection("buyer")

	err = buyerColl.FindOne(ctx, bson.M{"_id": buyerData.Id}).Decode(&buyer)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("buyer not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch buyer")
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
			Ss:    *&buyer.PersonalInfo.SS,
		},
		CompanyInfo: &model.BuyerCompanyInfo{
			Name:        buyer.CompanyInfo.Name,
			Website:     buyer.CompanyInfo.Website,
			Species:     buyer.CompanyInfo.Species,
			Certificate: buyer.CompanyInfo.TaxExemptCertificate,
			Logo:        buyer.CompanyInfo.Logo,
		},
		Token: "",
	}, nil
}
