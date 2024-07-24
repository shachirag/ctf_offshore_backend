package buyer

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

func GetAdminBuyers(ctx context.Context, db *database.DB, page int, limit int, search string) (*model.AdminBuyersPaginationResponse, error) {

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 15
	}

	buyerColl := db.GetCollection("buyer")

	filter := bson.M{}

	if search != "blank" {
		filter["personalInfo.name"] = primitive.Regex{Pattern: search, Options: "i"}
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})
	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := buyerColl.Find(ctx, filter, findOptions, sortOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("buyer not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch buyer")
	}
	defer cursor.Close(ctx)

	var buyers []*model.AdminBuyers
	for cursor.Next(ctx) {
		var buyer entity.BuyerEntity
		err := cursor.Decode(&buyer)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to decode buyers")
		}

		WouldYouRatherRes := model.AdminBuyers{
			ID:    buyer.Id.Hex(),
			Email: buyer.PersonalInfo.Email,
			Name:  buyer.PersonalInfo.Name,
			Role:  buyer.PersonalInfo.Role,
			PhoneNumber: &model.PhoneNumber{
				DialCode:    buyer.PersonalInfo.PhoneNumber.DialCode,
				CountryCode: buyer.PersonalInfo.PhoneNumber.CountryCode,
				Number:      buyer.PersonalInfo.PhoneNumber.Number,
			},
			Image: buyer.PersonalInfo.Image,
		}

		buyers = append(buyers, &WouldYouRatherRes)
	}

	totalCount, err := buyerColl.CountDocuments(ctx, filter)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to count buyers")
	}

	response := model.AdminBuyersPaginationResponse{
		Total:       int(totalCount),
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  int(math.Ceil(float64(totalCount) / float64(limit))),
		Buyers:      buyers,
	}

	return &response, nil
}
