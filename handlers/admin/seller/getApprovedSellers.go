package seller

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"math"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func GetApprovedSellers(ctx context.Context, db *database.DB, page int, limit int, search string) (*model.ApprovedSellersPaginationResponse, error) {

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 15
	}

	sellerColl := db.GetCollection("seller")

	filter := bson.M{
		"status":    "approved",
		"isDeleted": false,
	}

	if search != "blank" {
		filter["signUpInfo.name"] = primitive.Regex{Pattern: search, Options: "i"}
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := sellerColl.Find(ctx, filter, findOptions, sortOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("sellers not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch sellers")
	}
	defer cursor.Close(ctx)

	var sellers []*model.ApprovedSellers
	for cursor.Next(ctx) {
		var seller entity.SellerEntity
		err := cursor.Decode(&seller)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to decode sellers")
		}

		WouldYouRatherRes := model.ApprovedSellers{
			ID:    seller.Id.Hex(),
			Image: seller.PersonalInfo.Image,
			Email: seller.SignUpInfo.Email,
			Name:  seller.SignUpInfo.Name,
			Ein:   seller.CompanyInfo.EIN,
			PhoneNumber: &model.PhoneNumber{
				DialCode:    seller.SignUpInfo.PhoneNumber.DialCode,
				CountryCode: seller.SignUpInfo.PhoneNumber.CountryCode,
				Number:      seller.SignUpInfo.PhoneNumber.Number,
			},
		}

		sellers = append(sellers, &WouldYouRatherRes)
	}

	totalCount, err := sellerColl.CountDocuments(ctx, filter)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to count sellers")
	}

	response := model.ApprovedSellersPaginationResponse{
		Total:           int(totalCount),
		PerPage:         limit,
		CurrentPage:     page,
		TotalPages:      int(math.Ceil(float64(totalCount) / float64(limit))),
		ApprovedSellers: sellers,
	}

	return &response, nil
}
