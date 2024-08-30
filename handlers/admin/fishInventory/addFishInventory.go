package fishinventory

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"
	"fmt"
	"path/filepath"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func AddFishInventory(ctx context.Context, db *database.DB, data model.FishInventoryRequestInput) (*model.Response, error) {
	var (
		fishInventoryColl = db.GetCollection("fishInventory")
		fishInventory     entity.FishInventoryEntity
	)

	adminData, err := utils.ExtractAdminFromContext(ctx, db)
	if err != nil {
		return nil, err
	}

	var imageUrl string
	if data.Image != nil {
		imageFile := data.Image.File
		fileHeader := data.Image.Filename

		fileExtension := filepath.Ext(fileHeader)

		logoFileName := fmt.Sprintf("fish/%v%v", primitive.NewObjectID().Hex(), fileExtension)

		imageUrl, err = utils.UploadToS3(logoFileName, imageFile)
		if err != nil {
			return nil, gqlerror.Errorf("Failed to uplaod logo")
		}
	}

	id := primitive.NewObjectID()

	fishInventory = entity.FishInventoryEntity{
		Id:            id,
		SpeciesName:   data.SpeciesName,
		SellerPrice:   data.SellerPrice,
		BuyerPrice:    data.BuyerPrice,
		ConsumerPrice: data.ConsumerPrice,
		IsHide:        false,
		CreatedBy: entity.CreatedBy{
			Id:   adminData.Id,
			Type: adminData.Role,
		},
		Image:     imageUrl,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	_, err = fishInventoryColl.InsertOne(ctx, fishInventory)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to insert fishInventory")
	}

	return &model.Response{
		Message: "FishInventory Saved Successfully",
	}, nil
}
