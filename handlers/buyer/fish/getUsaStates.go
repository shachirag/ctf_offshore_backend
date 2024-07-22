package fish

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func UsaStates(ctx context.Context, db *database.DB) ([]string, error) {
	var usaStates entity.MiscEntity

	msicColl := db.GetCollection("misc")

	err := msicColl.FindOne(ctx, bson.M{"_id": "usaStates"}).Decode(&usaStates)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("usaStates not Found")
		}
		return nil, gqlerror.Errorf("Failed to fetch usaStates")
	}

	return usaStates.States, nil
}
