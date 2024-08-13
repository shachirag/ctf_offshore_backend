package auth

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/ses"
	jtoken "github.com/golang-jwt/jwt/v4"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

func SellerVerifyOtpForSignup(ctx context.Context, db *database.DB, sesClient *ses.Client, data model.VerifyOtpForSignUpRequestInput) (*model.SellerLoginResponse, error) {
	var (
		otpColl    = db.GetCollection("otp")
		sellerColl = db.GetCollection("seller")
		otpData    entity.OtpEntity
		seller     entity.SellerEntity
	)

	if data.Otp == "" {
		return nil, gqlerror.Errorf("Otp is required")
	}

	smallEmail := strings.ToLower(data.SignUpInfoReq.Email)

	otpFilter := bson.M{"email": smallEmail}

	err := otpColl.FindOne(ctx, otpFilter, options.FindOne().SetSort(bson.M{"createdAt": -1})).Decode(&otpData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("Invalid Otp")
		}

		return nil, gqlerror.Errorf("Internal Server Error")
	}

	if data.Otp != otpData.Otp {
		return nil, gqlerror.Errorf("Invalid Otp")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(data.SignUpInfoReq.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to hash password")
	}

	filter := bson.M{
		"signUpInfo.email": strings.ToLower(data.SignUpInfoReq.Email),
		"isDeleted":        false,
	}

	exists, err := sellerColl.CountDocuments(ctx, filter)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to count sellers")
	}

	if exists > 0 {
		return nil, gqlerror.Errorf("Email is already in use")
	}

	id := primitive.NewObjectID()

	file := data.PersonalInfoReq.Image.File
	fileHeader := data.PersonalInfoReq.Image.Filename

	fileExtension := filepath.Ext(fileHeader)

	fileName := fmt.Sprintf("seller/%v-profilepic%v", id.Hex(), fileExtension)

	imageURL, err := utils.UploadToS3(fileName, file)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to uplaod image")
	}

	var logoURL string
	if data.CompanyInfoReq.Logo != nil {
		logoFile := data.CompanyInfoReq.Logo.File
		fileHeader := data.CompanyInfoReq.Logo.Filename

		fileExtension := filepath.Ext(fileHeader)
		logoFileName := fmt.Sprintf("comapny/%v-logo%v", id.Hex(), fileExtension)

		logoURL, err = utils.UploadToS3(logoFileName, logoFile)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to upload logo")
		}
	}

	currentCount, err := sellerColl.CountDocuments(ctx, bson.M{})
	if err != nil {
		return nil, gqlerror.Errorf("Failed to count documents")
	}

	requestId := fmt.Sprintf("%06d", currentCount+1)
	species := strings.Split(data.CompanyInfoReq.Species, ",")

	seller = entity.SellerEntity{
		Id: id,
		SignUpInfo: entity.SignUpInfo{
			Name:  data.SignUpInfoReq.Name,
			Email: smallEmail,
			PhoneNumber: entity.PhoneNumber{
				DialCode:    data.SignUpInfoReq.PhoneNumber.DialCode,
				CountryCode: data.SignUpInfoReq.PhoneNumber.CountryCode,
				Number:      data.SignUpInfoReq.PhoneNumber.Number,
			},
			Password: string(hashedPassword),
		},
		IsDeleted: false,
		RequestId: requestId,
		CompanyInfo: entity.CompanyInfo{
			Name:                 data.CompanyInfoReq.Name,
			Website:              data.CompanyInfoReq.Website,
			State:                data.CompanyInfoReq.State,
			EIN:                  data.CompanyInfoReq.Ein,
			StateLicenseNumber:   data.CompanyInfoReq.StateLicenseNumber,
			FederalLicenseNumber: data.CompanyInfoReq.FederalLicenseNumber,
			Species:              species,
			Logo:                 &logoURL,
		},
		Status: "pending",
		PersonalInfo: entity.PersonalInfo{
			Address:  data.PersonalInfoReq.Address,
			Bio:      data.PersonalInfoReq.Bio,
			Image:    imageURL,
			ZipCode:  data.PersonalInfoReq.ZipCode,
			TownCity: data.PersonalInfoReq.TownCity,
			State:    data.PersonalInfoReq.SellerState,
		},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	_, err = sellerColl.InsertOne(ctx, seller)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to insert seller")
	}

	companyName := ""

	if data.CompanyInfoReq.Name != nil {
		companyName = *data.CompanyInfoReq.Name
	}

	var admins []entity.AdminEntity
	cursor, err := db.GetCollection("admin").Find(ctx, bson.M{"isDeleted": false})
	if err != nil {
		return nil, gqlerror.Errorf("failed to get admin")
	}
	if err = cursor.All(ctx, &admins); err != nil {
		return nil, gqlerror.Errorf("Internal Server Error")
	}

	adminEmails := make([]string, len(admins))
	for i, admin := range admins {
		adminEmails[i] = admin.Email
	}

	_, err = utils.SendSellerRequestEmail(sesClient, adminEmails, "Admin", data.SignUpInfoReq.Name, smallEmail, companyName, data.PersonalInfoReq.Address)
	if err != nil {
		return nil, gqlerror.Errorf("Error sending OTP to email: " + err.Error())
	}

	_secret := os.Getenv("JWT_SECRET_KEY")

	month := (time.Hour * 24) * 30
	claims := jtoken.MapClaims{
		"Id":    seller.Id,
		"email": smallEmail,
		"role":  "seller",
		"exp":   time.Now().Add(month * 6).Unix(),
	}

	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	_token, err := token.SignedString([]byte(_secret))
	if err != nil {
		return nil, gqlerror.Errorf("Token is not valid")
	}

	return &model.SellerLoginResponse{
		ID: seller.Id.Hex(),
		SignUpInfo: &model.LoginSignupInfo{
			Name:  data.SignUpInfoReq.Name,
			Email: data.SignUpInfoReq.Email,
			PhoneNumber: &model.PhoneNumber{
				DialCode:    data.SignUpInfoReq.PhoneNumber.DialCode,
				CountryCode: data.SignUpInfoReq.PhoneNumber.CountryCode,
				Number:      data.SignUpInfoReq.PhoneNumber.Number,
			},
		},
		CompanyInfo: &model.LoginCompanyInfo{
			Name:                 data.CompanyInfoReq.Name,
			Website:              data.CompanyInfoReq.Website,
			State:                data.CompanyInfoReq.State,
			Ein:                  data.CompanyInfoReq.Ein,
			StateLicenseNumber:   data.CompanyInfoReq.StateLicenseNumber,
			FederalLicenseNumber: data.CompanyInfoReq.FederalLicenseNumber,
			Species:              species,
			Logo:                 &logoURL,
		},
		PersonalInfo: &model.LoginPersonalInfo{
			Address: seller.PersonalInfo.Address,
			Bio:     seller.PersonalInfo.Bio,
			Image:   seller.PersonalInfo.Image,
		},
		Token:  _token,
		Status: seller.Status,
	}, nil
}
