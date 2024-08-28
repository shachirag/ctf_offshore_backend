package catches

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

func GetCatchDetail(ctx context.Context, db *database.DB, catchId string) (*model.CatchDetail, error) {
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
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("catch not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch catch")
	}

	var fishSpeices entity.FishInventoryEntity
	err = db.GetCollection("fishInventory").FindOne(ctx, bson.M{"_id": catch.Species.ID}).Decode(&fishSpeices)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("catch not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch catch")
	}

	images := []string{}
	if len(catch.Images) > 0 {
		images = catch.Images
	}

	return &model.CatchDetail{
		ID:            catch.Id.Hex(),
		PaymentStatus: catch.PaymentStatus,
		CatchInfo: &model.CatchInfo{
			FishSpecies:       catch.Species.Name,
			Images:            images,
			SpeciesID:         catch.Species.ID.Hex(),
			Weight:            catch.TotalWeight,
			TagNumber:         catch.TagNumber,
			DateTime:          catch.DateTime.Format("01/02/2006"),
			Story:             catch.Story,
			SellerPricePerLbs: catch.SellerPricePerLbs,
			BuyerPricePerLbs:  catch.BuyerPricePerLbs,
			Location:          catch.Location.Address,
			Latitude:          catch.Location.Coordinates[1],
			Longitude:         catch.Location.Coordinates[0],
			TotalPrice:        catch.SellerTotalPrice,
			BuyerTotalPrice:   catch.BuyerTotalPrice,
		},
		SellerInfo: &model.SellerInfo{
			ID:    seller.Id.Hex(),
			Name:  seller.SignUpInfo.Name,
			Image: seller.PersonalInfo.Image,
			Email: seller.SignUpInfo.Email,
			PhoneNumber: &model.PhoneNumber{
				DialCode:    seller.SignUpInfo.PhoneNumber.DialCode,
				Number:      seller.SignUpInfo.PhoneNumber.Number,
				CountryCode: seller.SignUpInfo.PhoneNumber.CountryCode,
			},
		},
		FishSpeciesImage: fishSpeices.Image,
	}, nil
}
