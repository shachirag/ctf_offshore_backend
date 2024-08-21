package catches

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/graph/model"
	"strconv"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func EditCatch(ctx context.Context, db *database.DB, catchId string, input model.EditCatchRequestInput) (*model.Response, error) {
	var (
		catchColl = db.GetCollection("catch")
	)

	catchObjID, err := primitive.ObjectIDFromHex(catchId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid catch Id")
	}

	longitude, err := strconv.ParseFloat(input.Longitude, 64)
	if err != nil {
		return nil, gqlerror.Errorf("invalid longitude format")
	}

	latitude, err := strconv.ParseFloat(input.Latitude, 64)
	if err != nil {
		return nil, gqlerror.Errorf("invalid latitude format")
	}

	filter := bson.M{"_id": catchObjID}

	update := bson.M{
		"$set": bson.M{
			"location.address":     input.Location,
			"location.type":        "Point",
			"location.coordinates": []float64{longitude, latitude},
			"tagNumber":            input.TagNumber,
			"story":                input.Story,
			"pricePerLbs":          input.PricePerLbs,
			"totalWeight":          input.TotalWeight,
			"totalPrice":           input.TotalPrice,
			"updatedAt":            time.Now().UTC(),
		},
	}

	updateRes, err := catchColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to update catch")
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("No catch found")
	}

	return &model.Response{
		Message: "Catch Updated Successfully",
	}, nil
}
