package auth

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

func ConsumerEditProfile(ctx context.Context, db *database.DB, input model.ConsumerEditProfileRequestInput) (*model.Response, error) {
	var (
		consumerColl = db.GetCollection("consumer")
	)

	consumerData, err := utils.ExtractConsumerFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	filter := bson.M{"_id": consumerData.Id}

	var imageURL string
	if input.NewProfileImageFile != nil {
		file := input.NewProfileImageFile.File
		fileHeader := input.NewProfileImageFile.Filename

		fileExtension := filepath.Ext(fileHeader)
		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("consumer/%v-profilepic%v", id.Hex(), fileExtension)

		imageURL, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to upload image")
		}
	} else {
		imageURL = input.OldProfileImageURL
	}

	update := bson.M{
		"$set": bson.M{
			"firstName":               input.FirstName,
			"lastName":                input.LastName,
			"image":                   imageURL,
			"facebookHandle":          input.FacebookHandle,
			"instagramHandle":         input.InstagramHandle,
			"phoneNumber.dialCode":    input.PhoneNumber.DialCode,
			"phoneNumber.number":      input.PhoneNumber.Number,
			"phoneNumber.countryCode": input.PhoneNumber.CountryCode,
			"updatedAt":               time.Now().UTC(),
		},
	}

	updateRes, err := consumerColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to update consumer")
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("No consumer found")
	}

	return &model.Response{
		Message: "Profile Updated Successfully",
	}, nil
}
