package sellerRequests

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetSellerRequestDetail(ctx context.Context, db *database.DB, sellerId string) (*model.SellerRequest, error) {
	var seller entity.SellerEntity

	sellerObjID, err := primitive.ObjectIDFromHex(sellerId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid seller Id")
	}

	sellerColl := db.GetCollection("seller")

	err = sellerColl.FindOne(ctx, bson.M{"_id": sellerObjID}).Decode(&seller)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("seller not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch seller")
	}

	return &model.SellerRequest{
		ID: seller.Id.Hex(),
		PersonalInfo: &model.PersonalInfoData{
			Name:    seller.SignUpInfo.Name,
			Email:   seller.SignUpInfo.Email,
			Image:   seller.PersonalInfo.Image,
			Bio:     seller.PersonalInfo.Bio,
			Address: seller.PersonalInfo.Address,
			PhoneNumber: &model.PhoneNumber{
				DialCode:    seller.SignUpInfo.PhoneNumber.DialCode,
				CountryCode: seller.SignUpInfo.PhoneNumber.CountryCode,
				Number:      seller.SignUpInfo.PhoneNumber.Number,
			},
		},
		CompanyInfo: &model.CompanyInfoData{
			Name:                 seller.CompanyInfo.Name,
			Website:              seller.CompanyInfo.Website,
			Species:              seller.CompanyInfo.Species,
			Logo:                 seller.CompanyInfo.Logo,
			State:                seller.CompanyInfo.State,
			Ein:                  seller.CompanyInfo.EIN,
			StateLicenseNumber:   seller.CompanyInfo.StateLicenseNumber,
			FederalLicenseNumber: seller.CompanyInfo.FederalLicenseNumber,
		},
	}, nil
}
