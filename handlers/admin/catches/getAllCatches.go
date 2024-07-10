package catches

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

func GetAdminCatches(ctx context.Context, db *database.DB, page int, limit int, search string) (*model.AdminCatchesPaginationResponse, error) {

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 15
	}

	catchColl := db.GetCollection("catch")

	filter := bson.M{
		"status": "approved",
	}

	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := catchColl.Find(ctx, filter, findOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("catch not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch catches")
	}
	defer cursor.Close(ctx)

	// sellerFilter:=bson.M{
	// 	"_id":catch.
	// }
	// var seller entity.SellerEntity
	// err = db.GetCollection("seller").FindOne(ctx, filter).Decode(&seller)
	// if err != nil {
	// 	if err == mongo.ErrNoDocuments {
	// 		return nil, gqlerror.Errorf("seller not found")
	// 	}
	// 	return nil, gqlerror.Errorf("Internal server error while fetching the admin.")
	// }


	var sellers []*model.AdminCatches
	for cursor.Next(ctx) {
		var catch entity.CatchEntity
		err := cursor.Decode(&catch)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to decode catches")
		}

		image := ""
		if len(catch.Images) > 0 {
			image = catch.Images[0]
		}

		WouldYouRatherRes := model.AdminCatches{
			ID:         catch.Id.Hex(),
			Weight:     float64(catch.TotalWeight),
			Name:       catch.Species.Name,
			Image:      image,
			SellerName: "",
		}

		sellers = append(sellers, &WouldYouRatherRes)
	}

	totalCount, err := catchColl.CountDocuments(ctx, filter)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to count catches")
	}

	response := model.AdminCatchesPaginationResponse{
		Total:       int(totalCount),
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  int(math.Ceil(float64(totalCount) / float64(limit))),
		Catches:     sellers,
	}

	return &response, nil
}
