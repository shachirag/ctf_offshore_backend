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

func GetCatch(ctx context.Context, db *database.DB, catchId string) (*model.Catch, error) {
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

	fishInventoryColl := db.GetCollection("fishInventory")
	var fishInventory entity.FishInventoryEntity
	err = fishInventoryColl.FindOne(ctx, bson.M{"_id": catch.Species.ID}).Decode(&fishInventory)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("fishInventory not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch fishInventory")
	}

	images := []string{}
	if len(catch.Images) > 0 {
		images = catch.Images
	}

	return &model.Catch{
		ID:            catch.Id.Hex(),
		Name:          catch.Species.Name,
		SpeciesID:     catch.Species.ID.Hex(),
		Images:        images,
		Weight:        catch.TotalWeight,
		TagNumber:     catch.TagNumber,
		DateTime:      catch.DateTime.Format("01/02/2006"),
		Story:         catch.Story,
		Longitude:     catch.Location.Coordinates[0],
		Latitude:      catch.Location.Coordinates[1],
		Location:      catch.Location.Address,
		TotalPrice:    catch.SellerTotalPrice,
		Quantity:      catch.TotalWeight,
		Status:        catch.Status,
		PricePerLbs:   fishInventory.SellerPrice,
		PaymentStatus: catch.PaymentStatus,
	}, nil
}
