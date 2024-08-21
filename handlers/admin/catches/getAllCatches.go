package catches

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils/dataAccess"
	"math"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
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
		"status":    "pending",
		"isDeleted": false,
	}

	if search != "blank" {
		filter["species.name"] = primitive.Regex{Pattern: search, Options: "i"}
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := catchColl.Find(ctx, filter, findOptions, sortOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("catch not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch catches")
	}
	defer cursor.Close(ctx)

	var sellers []*model.AdminCatches
	var sellerIDs []primitive.ObjectID
	var catches []entity.CatchEntity

	for cursor.Next(ctx) {
		var catch entity.CatchEntity
		err := cursor.Decode(&catch)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to decode catches")
		}
		catches = append(catches, catch)
		sellerIDs = append(sellerIDs, catch.SellerID)
	}

	sellerDetails, err := dataAccess.FetchSellerDetails(ctx, db, sellerIDs)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch seller details")
	}

	for _, catch := range catches {
		image := ""
		if len(catch.Images) > 0 {
			image = catch.Images[0]
		}

		sellerName := ""
		if seller, ok := sellerDetails[catch.SellerID]; ok {
			sellerName = seller.SignUpInfo.Name
		}

		AdminCatchesRes := model.AdminCatches{
			ID:         catch.Id.Hex(),
			Weight:     float64(catch.TotalWeight),
			Name:       catch.Species.Name,
			Image:      image,
			SellerName: sellerName,
			TagNumber:  catch.TagNumber,
			DateTime:   catch.DateTime.Format("01/02/2006"),
		}

		sellers = append(sellers, &AdminCatchesRes)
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
