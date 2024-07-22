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

func EditSeller(ctx context.Context, db *database.DB, input model.SellerEditProfileRequestInput) (*model.Response, error) {
	var (
		sellerColl = db.GetCollection("seller")
	)

	sellerData, err := utils.ExtractSellerFromContext(ctx, db)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to get user from token")
	}

	filter := bson.M{"_id": sellerData.Id}

	var profileImageURL string
	if input.EditPersonalReqInfo.NewProfileImageFile != nil {
		file := input.EditPersonalReqInfo.NewProfileImageFile.File
		fileHeader := input.EditPersonalReqInfo.NewProfileImageFile.Filename

		fileExtension := filepath.Ext(fileHeader)
		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("seller/%v-profilepic%v", id.Hex(), fileExtension)

		profileImageURL, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to upload image")
		}
	} else {
		profileImageURL = input.EditPersonalReqInfo.OldProfileImageURL
	}

	var companyLogo string
	if input.EditCompanyReqInfo.NewLogoFile != nil {
		file := input.EditCompanyReqInfo.NewLogoFile.File
		fileHeader := input.EditCompanyReqInfo.NewLogoFile.Filename

		fileExtension := filepath.Ext(fileHeader)
		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("comapny/%v-logo%v", id.Hex(), fileExtension)

		companyLogo, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to upload image")
		}
	} else {
		companyLogo = input.EditCompanyReqInfo.OldLogoURL
	}

	update := bson.M{
		"$set": bson.M{
			"signUpInfo.name":                    input.EditSignUpReqInfo.Name,
			"signUpInfo.phoneNumber.dialCode":    input.EditSignUpReqInfo.PhoneNumber.DialCode,
			"signUpInfo.phoneNumber.countryCode": input.EditSignUpReqInfo.PhoneNumber.CountryCode,
			"signUpInfo.phoneNumber.number":      input.EditSignUpReqInfo.PhoneNumber.Number,
			"personalInfo.address":               input.EditPersonalReqInfo.Address,
			"personalInfo.bio":                   input.EditPersonalReqInfo.Bio,
			"personalInfo.image":                 profileImageURL,
			"companyInfo.name":                   input.EditCompanyReqInfo.Name,
			"companyInfo.website":                input.EditCompanyReqInfo.Website,
			"companyInfo.species":                input.EditCompanyReqInfo.Species,
			"companyInfo.state":                  input.EditCompanyReqInfo.State,
			"companyInfo.stateLicenseNumber":     input.EditCompanyReqInfo.StateLicenseNumber,
			"companyInfo.federalLicenseNumber":   input.EditCompanyReqInfo.FederalLicenseNumber,
			"companyInfo.ein":                    input.EditCompanyReqInfo.Ein,
			"companyInfo.logo":                   companyLogo,
			"updatedAt":                          time.Now().UTC(),
		},
	}

	updateRes, err := sellerColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to update seller")
	}

	if updateRes.MatchedCount == 0 {
		return nil, gqlerror.Errorf("No seller found")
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
