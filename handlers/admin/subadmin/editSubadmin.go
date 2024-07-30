package subadmin

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"
	"fmt"
	"path/filepath"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func EditSubadmin(ctx context.Context, db *database.DB, subadminId string, input model.EditSubadminRequestInput) (*model.Response, error) {
	var (
		subadminColl = db.GetCollection("admin")
	)

	subadminObjID, err := primitive.ObjectIDFromHex(subadminId)
	if err != nil {
		return nil, gqlerror.Errorf("invalid subadmin Id")
	}

	filter := bson.M{"_id": subadminObjID}

	var imageURL string
	if input.NewImageFile != nil {
		file := input.NewImageFile.File
		fileHeader := input.NewImageFile.Filename

		fileExtension := filepath.Ext(fileHeader)
		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("subadmin/%v%v", id.Hex(), fileExtension)

		imageURL, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to upload image")
		}
	} else {
		imageURL = input.OldImageURL
	}

	update := bson.M{
		"$set": bson.M{
			"firstName": input.FirstName,
			"lastName":  input.LastName,
			"image":     imageURL,
			"updatedAt": time.Now().UTC(),
		},
	}

	updateRes, err := subadminColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to update subadmin")
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("No subadmin found")
	}

	return &model.Response{
		Message: "Subadmin Updated Successfully",
	}, nil
}
