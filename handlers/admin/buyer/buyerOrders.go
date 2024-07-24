package buyer

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"math"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func GetAdminBuyerOrders(ctx context.Context, db *database.DB, page int, limit int, status string, buyerId string) (*model.AdminBuyerOrdersPaginationResponse, error) {

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 15
	}

	buyerObjID, err := primitive.ObjectIDFromHex(buyerId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid buyer Id")
	}

	orderColl := db.GetCollection("order")

	filter := bson.M{
		"buyer.id": buyerObjID,
		"status":   status,
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})
	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := orderColl.Find(ctx, filter, findOptions, sortOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("orders not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch orders")
	}
	defer cursor.Close(ctx)

	var orders []*model.AdminBuyerOrders
	for cursor.Next(ctx) {
		var order entity.OrderEntity
		err := cursor.Decode(&order)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to decode orders")
		}

		orderPlaced := order.CreatedAt.Format(time.DateTime)
		orderCompleted := ""
		if order.OrderCompleted != nil {
			orderCompleted = order.OrderCompleted.Format(time.DateTime)
		}

		var totalOrderCount int
		var firstOrderItemName string
		if len(order.Items) > 0 {
			totalOrderCount = len(order.Items)
			firstOrderItemName = order.Items[0].Name
		}

		WouldYouRatherRes := model.AdminBuyerOrders{
			ID:                order.Id.Hex(),
			OrderID:           order.OrderId,
			Amount:            order.OrderPrice.TotalPrice,
			TotalItemsInOrder: totalOrderCount - 1,
			FistItemName:      firstOrderItemName,
			OrderPlaced:       &orderPlaced,
			OrderCompleted:    &orderCompleted,
		}

		orders = append(orders, &WouldYouRatherRes)
	}

	totalCount, err := orderColl.CountDocuments(ctx, filter)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to count orders")
	}

	response := model.AdminBuyerOrdersPaginationResponse{
		Total:       int(totalCount),
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  int(math.Ceil(float64(totalCount) / float64(limit))),
		Orders:      orders,
	}

	return &response, nil
}
