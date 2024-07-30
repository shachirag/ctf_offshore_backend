package fish

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetBuyerFishCatchDetail(ctx context.Context, db *database.DB, catchId string) (*model.BuyerCatchByFish, error) {
	var catch entity.CatchEntity

	catchObjID, err := primitive.ObjectIDFromHex(catchId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid catch Id")
	}

	catchColl := db.GetCollection("catch")

	err = catchColl.FindOne(ctx, bson.M{"_id": catchObjID}).Decode(&catch)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("catch not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch catch")
	}

	var seller entity.SellerEntity
	err = db.GetCollection("seller").FindOne(ctx, bson.M{"_id": catch.SellerID}).Decode(&seller)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch seller")
	}

	var fish entity.FishInventoryEntity
	err = db.GetCollection("fishInventory").FindOne(ctx, bson.M{"_id": catch.Species.ID}).Decode(&fish)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch fish")
	}

	images := []string{}
	if len(catch.Images) > 0 {
		images = catch.Images
	}

	return &model.BuyerCatchByFish{
		ID: catch.Id.Hex(),
		BuyerSellerInfo: &model.BuyerSellerInfo{
			Name:  seller.SignUpInfo.Name,
			Email: seller.SignUpInfo.Email,
			Image: seller.PersonalInfo.Image,
			PhoneNumber: &model.PhoneNumber{
				DialCode:    seller.SignUpInfo.PhoneNumber.DialCode,
				CountryCode: seller.SignUpInfo.PhoneNumber.CountryCode,
				Number:      seller.SignUpInfo.PhoneNumber.Number,
			},
		},
		BuyerCatchInfo: &model.BuyerCatchInfo{
			FishSpecies: catch.Species.Name,
			Weight:      catch.TotalWeight,
			TagNumber:   catch.TagNumber,
			DateTime:    catch.DateTime.Format("01/02/2006"),
			Location:    catch.Location.Address,
			Story:       catch.Story,
			Images:      images,
			Longitude:   catch.Location.Coordinates[0],
			Latitude:    catch.Location.Coordinates[1],
		},
		CatchSummary: &model.CatchSummary{
			PricePerLbs: fish.BuyerPrice,
			Quantity:    catch.TotalWeight,
			TotalPrice:  fish.BuyerPrice * catch.TotalWeight,
		},
	}, nil
}
