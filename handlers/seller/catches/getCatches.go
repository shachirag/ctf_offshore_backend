package catches

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"
	"math"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func GetAllCatches(ctx context.Context, db *database.DB, page int, limit int, status string) (*model.GetCatchesPaginationResponse, error) {

	sellerData, err := utils.ExtractSellerFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 15
	}

	sellerColl := db.GetCollection("catch")

	filter := bson.M{
		"status":    status,
		"sellerId":  sellerData.Id,
		"isDeleted": false,
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})
	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := sellerColl.Find(ctx, filter, findOptions, sortOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("catch not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch catches")
	}
	defer cursor.Close(ctx)

	var sellers []*model.AllCatches
	for cursor.Next(ctx) {
		var catch entity.CatchEntity
		err := cursor.Decode(&catch)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to decode catches")
		}

		image := ""
		if catch.Images != nil && len(catch.Images) > 0 {
			image = catch.Images[0]
		}

		catchesRes := model.AllCatches{
			ID:        catch.Id.Hex(),
			Weight:    float64(catch.TotalWeight),
			Name:      catch.Species.Name,
			Image:     image,
			TagNumber: catch.TagNumber,
			DateTime:  catch.DateTime.Format("01/02/2006"),
		}

		sellers = append(sellers, &catchesRes)
	}

	totalCount, err := sellerColl.CountDocuments(ctx, filter)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to count catches")
	}

	response := model.GetCatchesPaginationResponse{
		Total:       int(totalCount),
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  int(math.Ceil(float64(totalCount) / float64(limit))),
		Catches:     sellers,
	}

	return &response, nil
}
