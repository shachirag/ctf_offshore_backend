package catches

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"
	"fmt"
	"path/filepath"
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func AddCatch(ctx context.Context, db *database.DB, sesClient *ses.Client, data model.CatchRequestInput) (*model.Response, error) {
	var (
		catchColl = db.GetCollection("catch")
		catch     entity.CatchEntity
	)

	sellerData, err := utils.ExtractSellerFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	filter := bson.M{
		"tagNumber": data.TagNumber,
		"isDeleted": false,
	}

	exists, err := catchColl.CountDocuments(ctx, filter)
	if err != nil {
		return nil, gqlerror.Errorf("Database error: " + err.Error())
	}

	if exists > 0 {
		return nil, gqlerror.Errorf("The tag number '%s' is already in use. Please use a different tag number.", data.TagNumber)
	}

	fishObjID, err := primitive.ObjectIDFromHex(data.SpeciesID)
	if err != nil {
		return nil, gqlerror.Errorf("invalid fishInventory Id")
	}

	var fishInventory entity.FishInventoryEntity
	err = db.GetCollection("fishInventory").FindOne(ctx, bson.M{"_id": fishObjID}).Decode(&fishInventory)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to fetch fishInventory")
	}

	imagesFiles := data.FishImages
	if len(imagesFiles) == 0 {
		return nil, gqlerror.Errorf("One image mandatary to upload")
	}

	dateTime, err := utils.ParseDate(data.DateTime)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to covert date")
	}

	dateTimeUtc := dateTime.UTC()

	id := primitive.NewObjectID()

	longitude, err := strconv.ParseFloat(data.Longitude, 64)
	if err != nil {
		return nil, gqlerror.Errorf("invalid longitude format")
	}

	latitude, err := strconv.ParseFloat(data.Latitude, 64)
	if err != nil {
		return nil, gqlerror.Errorf("invalid latitude format")
	}

	catch = entity.CatchEntity{
		Id: id,
		Location: entity.Location{
			Coordinates: []float64{longitude, latitude},
			Type:        "Point",
			Address:     data.Location,
		},
		IsDeleted:         false,
		SellerPricePerLbs: data.PricePerLbs,
		BuyerPricePerLbs:  fishInventory.BuyerPrice,
		Story:             data.Story,
		DateTime:          dateTimeUtc,
		Species: entity.Species{
			ID:   fishObjID,
			Name: fishInventory.SpeciesName,
		},
		SellerID:            sellerData.Id,
		TagNumber:           data.TagNumber,
		TotalWeight:         data.TotalWeight,
		SellerTotalPrice:    data.TotalPrice,
		ConsumerPricePerLbs: fishInventory.ConsumerPrice,
		ConsumerTotalPrice:  fishInventory.ConsumerPrice * data.TotalWeight,
		BuyerTotalPrice:     fishInventory.BuyerPrice * data.TotalWeight,
		Status:              "pending",
		PaymentStatus:       "Pending",
		CreatedAt:           time.Now().UTC(),
		UpdatedAt:           time.Now().UTC(),
		SellerCatch: entity.SellerCatch{
			Location: entity.Location{
				Coordinates: []float64{longitude, latitude},
				Type:        "Point",
				Address:     data.Location,
			},
			IsDeleted:         false,
			SellerPricePerLbs: data.PricePerLbs,
			BuyerPricePerLbs:  fishInventory.BuyerPrice,
			Story:             data.Story,
			DateTime:          dateTimeUtc,
			Species: entity.Species{
				ID:   fishObjID,
				Name: fishInventory.SpeciesName,
			},
			ConsumerPricePerLbs: fishInventory.ConsumerPrice,
			ConsumerTotalPrice:  fishInventory.ConsumerPrice * data.TotalWeight,
			TagNumber:           data.TagNumber,
			TotalWeight:         data.TotalWeight,
			SellerTotalPrice:    data.TotalPrice,
			BuyerTotalPrice:     fishInventory.BuyerPrice * data.TotalWeight,
			CreatedAt:           time.Now().UTC(),
			UpdatedAt:           time.Now().UTC(),
		},
	}

	for _, upload := range imagesFiles {

		fileHeader := upload.Filename

		fileExtension := filepath.Ext(fileHeader)
		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("catch/%v-images%v", id.Hex(), fileExtension)

		imageURL, err := utils.UploadToS3(fileName, upload.File)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to upload images")
		}
		catch.Images = append(catch.Images, imageURL)
		catch.SellerCatch.Images = append(catch.SellerCatch.Images, imageURL)
	}

	_, err = catchColl.InsertOne(ctx, catch)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to insert catch")
	}

	var admins []entity.AdminEntity
	cursor, err := db.GetCollection("admin").Find(ctx, bson.M{"isDeleted": false})
	if err != nil {
		return nil, gqlerror.Errorf("failed to get admin")
	}
	if err = cursor.All(ctx, &admins); err != nil {
		return nil, gqlerror.Errorf("Internal Server Error")
	}

	serverTime := time.Now().UTC()
	adminEmails := make([]string, len(admins))
	adminLocalTimes := make([]string, len(admins))
	for i, admin := range admins {
		adminEmails[i] = admin.Email
		loc, err := time.LoadLocation(admin.TimeZone)
		if err != nil {
			adminLocalTimes[i] = serverTime.Format("01/02/2006 15:04") + " UTC"
		} else {
			localTime := serverTime.In(loc)
			adminLocalTimes[i] = localTime.Format("01/02/2006 15:04") + " (" + admin.TimeZone + ")"
		}
	}

	_, err = utils.SendCatchOfTheDayEmail(sesClient, adminEmails, "Admin", sellerData.SignUpInfo.Name, fishInventory.SpeciesName, data.TotalWeight, data.Location, adminLocalTimes)
	if err != nil {
		return nil, gqlerror.Errorf("Error sending OTP to email: " + err.Error())
	}

	return &model.Response{
		Message: "Catch added Successfully",
	}, nil
}
