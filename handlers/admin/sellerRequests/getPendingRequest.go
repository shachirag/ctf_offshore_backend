package sellerRequests

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"math"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func GetPendingRequests(ctx context.Context, db *database.DB, page int, limit int) (*model.SellerRequestsPaginationResponse, error) {

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 15
	}

	sellerColl := db.GetCollection("seller")

	filter := bson.M{
		"status":    "pending",
		"isDeleted": false,
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})
	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := sellerColl.Find(ctx, filter, findOptions, sortOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("pending requets not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch pendingRequets")
	}
	defer cursor.Close(ctx)

	var sellers []*model.SellerRequests
	for cursor.Next(ctx) {
		var seller entity.SellerEntity
		err := cursor.Decode(&seller)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to decode pending requets")
		}

		WouldYouRatherRes := model.SellerRequests{
			ID:        seller.Id.Hex(),
			RequestID: seller.RequestId,
			Name:      seller.SignUpInfo.Name,
			Ein:       seller.CompanyInfo.EIN,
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
		return nil, gqlerror.Errorf("Failed to count pending requets")
	}

	response := model.SellerRequestsPaginationResponse{
		Total:          int(totalCount),
		PerPage:        limit,
		CurrentPage:    page,
		TotalPages:     int(math.Ceil(float64(totalCount) / float64(limit))),
		SellerRequests: sellers,
	}

	return &response, nil
}
