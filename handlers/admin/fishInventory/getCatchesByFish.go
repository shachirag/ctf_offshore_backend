package fishinventory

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

func GetCatchesByFish(ctx context.Context, db *database.DB, page int, limit int, fishId string, search string) (*model.CatchByFishPaginationResponse, error) {

	fishObjId, err := primitive.ObjectIDFromHex(fishId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid fish Id")
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 15
	}

	catchColl := db.GetCollection("catch")

	// orderColl := db.GetCollection("order")

	// orderFilter := bson.M{
	// 	"items": bson.M{
	// 		"$elemMatch": bson.M{
	// 			"catchId": bson.M{"$exists": true, "$ne": nil},
	// 		},
	// 	},
	// }

	// orderCursor, err := orderColl.Find(ctx, orderFilter)
	// if err != nil {
	// 	return nil, gqlerror.Errorf("Failed to fetch orders")
	// }
	// defer orderCursor.Close(ctx)

	// var catchIDsInOrders []primitive.ObjectID
	// for orderCursor.Next(ctx) {
	// 	var order entity.OrderEntity
	// 	err := orderCursor.Decode(&order)
	// 	if err != nil {
	// 		return nil, gqlerror.Errorf("Failed to decode orders")
	// 	}
	// 	for _, item := range order.Items {
	// 		catchIDsInOrders = append(catchIDsInOrders, item.CatchId)
	// 	}
	// }

	filter := bson.M{
		"status":     "approved",
		"species.id": fishObjId,
		"isDeleted":  false,
		"orderId":    bson.M{"$exists": false},
	}

	// if len(catchIDsInOrders) > 0 {
	// 	filter["_id"] = bson.M{"$nin": catchIDsInOrders}
	// }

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

	var catchesByFish []*model.CatchesByFish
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

		sellerName := ""
		if seller, ok := sellerDetails[catch.SellerID]; ok {
			sellerName = seller.SignUpInfo.Name
		}

		AdminCatchesRes := model.CatchesByFish{
			ID:         catch.Id.Hex(),
			Weight:     float64(catch.TotalWeight),
			TagNumber:  catch.TagNumber,
			DateTime:   catch.DateTime.Format("01/02/2006"),
			SellerName: sellerName,
		}

		catchesByFish = append(catchesByFish, &AdminCatchesRes)
	}

	totalCount, err := catchColl.CountDocuments(ctx, filter)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to count catches")
	}

	response := model.CatchByFishPaginationResponse{
		Total:       int(totalCount),
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  int(math.Ceil(float64(totalCount) / float64(limit))),
		Catches:     catchesByFish,
	}

	return &response, nil
}
