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
	"go.mongodb.org/mongo-driver/mongo"
)

func EditBuyer(ctx context.Context, db *database.DB, input model.BuyerEditProfileRequestInput) (*model.Response, error) {
	var (
		buyerColl = db.GetCollection("buyer")
	)

	buyerData, err := utils.ExtractBuyerFromContext(ctx, db)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to get user from token")
	}

	filter := bson.M{"_id": buyerData.Id}

	var profileImageURL string
	if input.PersonalInfoReq.NewImageFile != nil {
		file := input.PersonalInfoReq.NewImageFile.File
		fileHeader := input.PersonalInfoReq.NewImageFile.Filename

		fileExtension := filepath.Ext(fileHeader)
		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("buyer/%v-profilepic%v", id.Hex(), fileExtension)

		profileImageURL, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to upload image")
		}
	} else {
		profileImageURL = input.PersonalInfoReq.OldImageURL
	}

	var companyLogo string
	if input.CompanyInfoReq.NewLogoFile != nil {
		file := input.CompanyInfoReq.NewLogoFile.File
		fileHeader := input.CompanyInfoReq.NewLogoFile.Filename

		fileExtension := filepath.Ext(fileHeader)
		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("comapny/%v-logo%v", id.Hex(), fileExtension)

		companyLogo, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to upload image")
		}
	} else {
		companyLogo = input.CompanyInfoReq.OldLogoURL
	}

	var certificate string
	if input.CompanyInfoReq.NewCertificateFile != nil {
		file := input.CompanyInfoReq.NewCertificateFile.File
		fileHeader := input.CompanyInfoReq.NewCertificateFile.Filename

		fileExtension := filepath.Ext(fileHeader)
		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("certificate/%v-logo%v", id.Hex(), fileExtension)

		certificate, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to upload certificate")
		}
	} else {
		certificate = input.CompanyInfoReq.OldCertificateURL
	}

	update := bson.M{
		"$set": bson.M{
			"personalInfo.name":                    input.PersonalInfoReq.Name,
			"personalInfo.phoneNumber.dialCode":    input.PersonalInfoReq.PhoneNumber.DialCode,
			"personalInfo.phoneNumber.countryCode": input.PersonalInfoReq.PhoneNumber.CountryCode,
			"personalInfo.phoneNumber.number":      input.PersonalInfoReq.PhoneNumber.Number,
			"personalInfo.address":                 input.PersonalInfoReq.Address,
			"personalInfo.ein":                     input.PersonalInfoReq.Ein,
			"personalInfo.role":                    input.PersonalInfoReq.Role,
			"personalInfo.image":                   profileImageURL,
			"companyInfo.name":                     input.CompanyInfoReq.Name,
			"companyInfo.website":                  input.CompanyInfoReq.Website,
			"companyInfo.species":                  input.CompanyInfoReq.Species,
			"companyInfo.logo":                     companyLogo,
			"companyInfo.taxExemptCertificate":     certificate,
			"updatedAt":                            time.Now().UTC(),
		},
	}

	session, err := db.GetMongoClient().StartSession()
	if err != nil {
		return nil, gqlerror.Errorf("Failed to start session")
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		updateRes, err := buyerColl.UpdateOne(ctx, filter, update)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to update buyer")
		}

		if updateRes.MatchedCount == 0 {
			return nil, gqlerror.Errorf("No buyer found")
		}

		orderUpdate := bson.M{
			"$set": bson.M{
				"user.name":    input.PersonalInfoReq.Name,
				"user.image":   profileImageURL,
				"user.address": input.PersonalInfoReq.Address,
			},
		}

		orderFilter := bson.M{
			"user.id": buyerData.Id,
		}

		_, err = db.GetCollection("order").UpdateOne(sessCtx, orderFilter, orderUpdate)
		if err != nil && err != mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("Internal server error while fetching the fish.")
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return nil, gqlerror.Errorf("Transaction failed: %v", err)
	}

	return &model.Response{
		Message: "Profile Updated Successfully",
	}, nil
}

// curl --location 'http://localhost:5070/query' \
// --header 'X-GraphQL-Operation-Name: EditCustomer' \
// --header 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJJZCI6IjY2ODI1MmJkMDA0YjkxZGIyOTZiNGEwYiIsImVtYWlsIjoiY2hpcmFnc2hhcm1hNzU3NTdAZ21haWwuY29tIiwiZXhwIjoxNzM1NDcxMjAzLCJyb2xlIjoiY3VzdG9tZXIifQ.PbsCuq9TRp3NXumqtRIgB4_v6VWwup5jZrZCjDoNn_k' \
// --form 'operations="{\"query\":\"mutation EditProfile(\$input: EditProfileRequestInput\!) { editProfile(input: \$input) { message } }\",\"variables\":{\"input\":{\"name\":\"John Doe\",\"oldProfileImageUrl\":\"\"}}}"' \
// --form 'map="{\"profileImageFile\": [\"variables.input.newProfileImageFile\"]}"' \
// --form 'profileImageFile=@"/C:/Users/Chirag Sharma/Downloads/667bec9692362abd2c870718-image-Steve+Picture+3.jpg"'

// curl --location 'http://localhost:5070/query' \
// --header 'X-GraphQL-Operation-Name: EditCustomer' \
// --header 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJJZCI6IjY2ODI1MmJkMDA0YjkxZGIyOTZiNGEwYiIsImVtYWlsIjoiY2hpcmFnc2hhcm1hNzU3NTdAZ21haWwuY29tIiwiZXhwIjoxNzM1NDcxMjAzLCJyb2xlIjoiY3VzdG9tZXIifQ.PbsCuq9TRp3NXumqtRIgB4_v6VWwup5jZrZCjDoNn_k' \
// --form 'operations="{\"query\":\"mutation EditProfile(\$input: EditProfileRequestInput\!) { editProfile(input: \$input) { message } }\",\"variables\":{\"input\":{\"name\":\"John Doe\",\"oldProfileImageUrl\":\"https://laughifi-s3-bucket-dev.s3.us-east-1.amazonaws.com/customer/6683e52d0a32942d3b6c676c-profilepic.jpg\",\"newProfileImageFile\":null}}}"' \
// --form 'map="{}"'
