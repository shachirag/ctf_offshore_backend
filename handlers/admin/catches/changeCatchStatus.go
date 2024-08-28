package catches

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func CatchChangeStatus(ctx context.Context, db *database.DB, sesClient *ses.Client, sellerId string, status string) (*model.Response, error) {
	var (
		catchColl = db.GetCollection("catch")
		catch     entity.CatchEntity
	)

	adminData, err := utils.ExtractAdminFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	catchObjId, err := primitive.ObjectIDFromHex(sellerId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid catch Id")
	}

	filter := bson.M{"_id": catchObjId}

	err = db.GetCollection("catch").FindOne(ctx, filter).Decode(&catch)
	if err != nil {
		return nil, gqlerror.Errorf("Internal server error while fetching the catch.")
	}

	sellerFilter := bson.M{
		"_id": catch.SellerID,
	}

	var seller entity.SellerEntity
	err = db.GetCollection("seller").FindOne(ctx, sellerFilter).Decode(&seller)
	if err != nil {
		return nil, gqlerror.Errorf("Internal server error while fetching the seller.")
	}

	update := bson.M{
		"$set": bson.M{
			"status":          status,
			"approvedBy.id":   adminData.Id,
			"approvedBy.type": adminData.Role,
			"updatedAt":       time.Now().UTC(),
		},
	}

	session, err := db.GetMongoClient().StartSession()
	if err != nil {
		return nil, gqlerror.Errorf("Failed to start session")
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

		updateRes, err := catchColl.UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to update catch status")
		}

		if updateRes.MatchedCount == 0 {
			return nil, gqlerror.Errorf("No catch found")
		}

		if status == "approved" {
			sellerFilter := bson.M{
				"_id": catch.SellerID,
			}

			sellerUpdate := bson.M{
				"$set": bson.M{
					"totalEarnings": seller.TotalEarnings + catch.SellerTotalPrice,
				},
			}

			_, err = db.GetCollection("seller").UpdateOne(sessCtx, sellerFilter, sellerUpdate)
			if err != nil {
				return nil, gqlerror.Errorf("failed to update earnings.")
			}
		}

		fishFilter := bson.M{
			"_id": catch.Species.ID,
		}

		var fish entity.FishInventoryEntity
		err = db.GetCollection("fishInventory").FindOne(ctx, fishFilter).Decode(&fish)
		if err != nil {
			return nil, gqlerror.Errorf("Internal server error while fetching the fish.")
		}

		if status == "approved" {
			fishUpdate := bson.M{
				"$set": bson.M{
					"quantityInStock": fish.QuantityInStock + catch.TotalWeight,
				},
			}
			_, err = db.GetCollection("fishInventory").UpdateOne(sessCtx, fishFilter, fishUpdate)
			if err != nil {
				return nil, gqlerror.Errorf("Internal server error while fetching the fish.")
			}
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return nil, gqlerror.Errorf("Transaction failed: %v", err)
	}

	if status == "approved" {
		_, err = utils.SendAcceptedCatchEmail(sesClient, seller.SignUpInfo.Email, seller.SignUpInfo.Name, catch.DateTime.Format("01/02/2006"), catch.Species.Name, catch.Location.Address, catch.TotalWeight)
		if err != nil {
			return nil, gqlerror.Errorf("Error sending approval email: " + err.Error())
		}
	} else if status == "rejected" {
		_, err = utils.SendRejectedCatchEmail(sesClient, seller.SignUpInfo.Email, seller.SignUpInfo.Name, catch.DateTime.Format("01/02/2006"), catch.Species.Name, catch.Location.Address, catch.TotalWeight)
		if err != nil {
			return nil, gqlerror.Errorf("Error sending rejection email: " + err.Error())
		}
	}

	return &model.Response{
		Message: "Status Updated Successfully",
	}, nil
}
