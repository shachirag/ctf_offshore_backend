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

func GetSellerData(ctx context.Context, db *database.DB) (*model.SellerLoginResponse, error) {
	var seller entity.SellerEntity

	sellerData, err := utils.ExtractSellerFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	sellerColl := db.GetCollection("seller")

	err = sellerColl.FindOne(ctx, bson.M{"_id": sellerData.Id}).Decode(&seller)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("seller not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch seller")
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
		Token:  "",
		Status: seller.Status,
	}, nil
}
