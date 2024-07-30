package subadmin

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

func GetSubadmins(ctx context.Context, db *database.DB, page int, limit int, search string) (*model.SubadminPaginationResponse, error) {

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 15
	}

	subadminColl := db.GetCollection("admin")

	filter := bson.M{
		"role":      "subadmin",
		"isDeleted": false,
	}

	if search != "blank" {
		filter["firstName"] = primitive.Regex{Pattern: search, Options: "i"}
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})
	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := subadminColl.Find(ctx, filter, findOptions, sortOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("subadmins not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch subadmins")
	}
	defer cursor.Close(ctx)

	var subadmins []*model.Subadmin
	for cursor.Next(ctx) {
		var subadmin entity.AdminEntity
		err := cursor.Decode(&subadmin)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to decode subadmins")
		}

		subadminRes := model.Subadmin{
			ID:        subadmin.Id.Hex(),
			FirstName: subadmin.FirstName,
			LastName:  subadmin.LastName,
			Email:     subadmin.Email,
			Image:     subadmin.Image,
			CreatedAt: subadmin.CreatedAt.Format("01/02/2006 15:04:05"),
		}

		subadmins = append(subadmins, &subadminRes)
	}

	totalCount, err := subadminColl.CountDocuments(ctx, filter)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to count subadmins")
	}

	response := model.SubadminPaginationResponse{
		Total:       int(totalCount),
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  int(math.Ceil(float64(totalCount) / float64(limit))),
		Subadmins:   subadmins,
	}

	return &response, nil
}
