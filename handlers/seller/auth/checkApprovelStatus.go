package auth

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func FetchApprovalStatus(ctx context.Context, db *database.DB) (*model.ApprovelStatusResponse, error) {

	var service entity.SellerEntity

	sellerData, err := utils.ExtractSellerFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	serviceColl := db.GetCollection("service")

	err = serviceColl.FindOne(ctx, bson.M{"_id": sellerData.Id}).Decode(&service)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("No User Found")
		}
		return nil, gqlerror.Errorf("Internal Server Error")
	}

	return &model.ApprovelStatusResponse{
		ID:             sellerData.Id.Hex(),
		ApprovelStatus: sellerData.Status,
	}, nil
}
