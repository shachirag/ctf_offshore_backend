package buyer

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

func GetAdminBuyerDetail(ctx context.Context, db *database.DB, buyerId string) (*model.AdminBuyer, error) {
	var buyer entity.BuyerEntity

	buyerObjID, err := primitive.ObjectIDFromHex(buyerId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid buyer Id")
	}

	buyerColl := db.GetCollection("buyer")

	err = buyerColl.FindOne(ctx, bson.M{"_id": buyerObjID}).Decode(&buyer)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("buyer not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch buyer")
	}

	return &model.AdminBuyer{
		ID: buyer.Id.Hex(),
		PersonalInfo: &model.BuyerPersonalInfoData{
			Name:    buyer.PersonalInfo.Name,
			Email:   buyer.PersonalInfo.Email,
			Image:   buyer.PersonalInfo.Image,
			Address: buyer.PersonalInfo.Address,
			PhoneNumber: &model.PhoneNumber{
				DialCode:    buyer.PersonalInfo.PhoneNumber.DialCode,
				CountryCode: buyer.PersonalInfo.PhoneNumber.CountryCode,
				Number:      buyer.PersonalInfo.PhoneNumber.Number,
			},
			Role:    buyer.PersonalInfo.Role,
			Ein:     buyer.CompanyInfo.Ein,
			Ss:      buyer.PersonalInfo.SS,
			AddedOn: buyer.CreatedAt.Format("01/02/2006 15:04:05"),
		},
		CompanyInfo: &model.BuyerCompanyInfoData{
			Name:        buyer.CompanyInfo.Name,
			Website:     buyer.CompanyInfo.Website,
			Species:     buyer.CompanyInfo.Species,
			Logo:        buyer.CompanyInfo.Logo,
			Certificate: buyer.CompanyInfo.TaxExemptCertificate,
		},
	}, nil
}
