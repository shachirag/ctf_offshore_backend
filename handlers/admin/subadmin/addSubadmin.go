package subadmin

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"
	"fmt"
	"math/rand"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func AddSubadmin(ctx context.Context, db *database.DB, sesClient *ses.Client, data model.AddSubadminRequestInput) (*model.Response, error) {
	var (
		adminColl = db.GetCollection("admin")
		admin     entity.AdminEntity
	)

	smallEmail := strings.ToLower(data.Email)

	filter := bson.M{
		"email":     smallEmail,
		"isDeleted": false,
	}

	exists, err := adminColl.CountDocuments(ctx, filter)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to count subadmin")
	}

	if exists > 0 {
		return nil, gqlerror.Errorf("Email is already in use")
	}

	var imageUrl string
	if data.Image != nil {
		imageFile := data.Image.File
		fileHeader := data.Image.Filename

		fileExtension := filepath.Ext(fileHeader)

		logoFileName := fmt.Sprintf("subadmin/%v%v", primitive.NewObjectID().Hex(), fileExtension)

		imageUrl, err = utils.UploadToS3(logoFileName, imageFile)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to upload image")
		}
	}

	password := make([]byte, 8)

	for i := range password {
		password[i] = charset[rand.Intn(len(charset))]
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to hash password")
	}

	id := primitive.NewObjectID()

	admin = entity.AdminEntity{
		Id:        id,
		Image:     imageUrl,
		FirstName: data.FirstName,
		LastName:  data.LastName,
		Email:     smallEmail,
		Password:  string(hashedPassword),
		Role:      "subadmin",
		IsDeleted: false,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	_, err = adminColl.InsertOne(ctx, admin)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to insert subadmin")
	}

	_, err = utils.SendSubadminPasswordEmail(sesClient, smallEmail, string(password), data.FirstName+" "+data.LastName)
	if err != nil {
		return nil, gqlerror.Errorf("Internal server error while sending the email")
	}

	return &model.Response{
		Message: "Subadmin Saved Successfully",
	}, nil
}
