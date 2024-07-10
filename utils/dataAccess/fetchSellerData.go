package dataAccess

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func FetchSellerDetails(ctx context.Context, db *database.DB, sellerIDs []primitive.ObjectID) (map[primitive.ObjectID]entity.SellerEntity, error) {
	sellerDetails := make(map[primitive.ObjectID]entity.SellerEntity)
	if len(sellerIDs) > 0 {
		sellerFilter := bson.M{"_id": bson.M{"$in": sellerIDs}}
		sellerCur, err := db.GetCollection("seller").Find(ctx, sellerFilter)
		if err != nil {
			return nil, err
		}
		defer sellerCur.Close(ctx)

		for sellerCur.Next(ctx) {
			var seller entity.SellerEntity
			err := sellerCur.Decode(&seller)
			if err != nil {
				return nil, err
			}
			sellerDetails[seller.Id] = seller
		}
	}
	return sellerDetails, nil
}
