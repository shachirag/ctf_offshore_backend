package order

import (
	"bytes"
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"ctfOffShore/utils"
	"fmt"
	"os"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"github.com/xuri/excelize/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func ExportOrders(ctx context.Context, db *database.DB, status string) (*model.ExportOrderResponse, error) {
	orderColl := db.GetCollection("order")

	filter := bson.M{
		"status": status,
	}

	var orders []entity.OrderEntity
	cursor, err := orderColl.Find(ctx, filter)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to get orders")
	}

	defer cursor.Close(ctx)

	catchIds := make(map[primitive.ObjectID]bool)
	for cursor.Next(ctx) {
		var orderData entity.OrderEntity
		if err := cursor.Decode(&orderData); err != nil {
			return nil, gqlerror.Errorf("Failed to decode orders")
		}
		orders = append(orders, orderData)

		for _, item := range orderData.Items {
			catchIds[item.CatchId] = true
		}
	}

	catchIDSlice := make([]primitive.ObjectID, 0, len(catchIds))
	for catchId := range catchIds {
		catchIDSlice = append(catchIDSlice, catchId)
	}

	catchDetailsMap := make(map[primitive.ObjectID]entity.CatchEntity)
	if len(catchIDSlice) > 0 {
		cursor, err := db.GetCollection("catch").Find(ctx, bson.M{"_id": bson.M{"$in": catchIDSlice}})
		if err != nil {
			return nil, fmt.Errorf("failed to get catch details: %v", err)
		}
		defer cursor.Close(ctx)

		for cursor.Next(ctx) {
			var catchData entity.CatchEntity
			if err := cursor.Decode(&catchData); err != nil {
				return nil, fmt.Errorf("failed to decode catch data: %v", err)
			}
			catchDetailsMap[catchData.Id] = catchData
		}
	}

	fileBuffer, err := createExcelFile(orders, catchDetailsMap)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to create excel file")
	}

	fileName := "excelFile.xlsx"
	if err := os.WriteFile(fileName, fileBuffer.Bytes(), 0644); err != nil {
		return nil, gqlerror.Errorf("Failed to save excel file")
	}

	file, err := os.Open(fileName)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to open excel file")
	}
	defer file.Close()

	exportTime := time.Now().UTC()
	id := primitive.NewObjectID()
	fileName = fmt.Sprintf("exportFile/%v-orders-%s.xlsx", id.Hex(), exportTime)

	csvPath, err := utils.UploadToS3(fileName, file)
	if err != nil {
		return nil, gqlerror.Errorf("Failed to upload S3")
	}

	return &model.ExportOrderResponse{
		Path: csvPath,
	}, nil
}

func createExcelFile(orders []entity.OrderEntity, catchDetailsMap map[primitive.ObjectID]entity.CatchEntity) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	sheetName := "Sheet1"
	f.NewSheet(sheetName)

	if len(orders) == 0 {
		return nil, fmt.Errorf("no orders to export")
	}

	headers := []string{"Fish Type", "Weight (lbs)", "Tag Number", "Date", "Buyer Name", "Seller Price/Lb", "Buyer Price/Lb", "Seller Total", "Buyer Total"}
	boldStyle, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	if err != nil {
		return nil, err
	}

	greyFillStyle, err := f.NewStyle(&excelize.Style{
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"D3D3D3"},
			Pattern: 1,
		},
	})
	if err != nil {
		return nil, err
	}

	headerTitle := "CTF Offshore - Fish Inventory"
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold: true,
			Size: 18,
		},
	})
	if err != nil {
		return nil, err
	}
	f.SetCellValue(sheetName, "A1", headerTitle)
	f.MergeCell(sheetName, "A1", fmt.Sprintf("%s1", columnNumberToName(len(headers))))
	f.SetCellStyle(sheetName, "A1", fmt.Sprintf("%s1", columnNumberToName(len(headers))), headerStyle)

	exportDateRow := 2
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", exportDateRow), "Export Date:")
	exportDate := time.Now().Format("2/1/2006")
	f.SetCellValue(sheetName, fmt.Sprintf("B%d", exportDateRow), exportDate)
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", exportDateRow), fmt.Sprintf("B%d", exportDateRow), boldStyle)

	emptyRow := exportDateRow + 2

	for i, header := range headers {
		cell := fmt.Sprintf("%s3", columnNumberToName(i+1))
		f.SetCellValue(sheetName, cell, header)
		f.SetCellStyle(sheetName, cell, cell, boldStyle)
		f.SetCellStyle(sheetName, cell, cell, greyFillStyle)
	}

	maxWidths := []int{15, 15, 15, 15, 25, 15, 15, 15, 15}

	fishMap := make(map[string][]entity.OrderEntity)
	for _, order := range orders {
		for _, item := range order.Items {
			fishMap[item.Name] = append(fishMap[item.Name], order)
		}
	}

	row := emptyRow + 1
	var grandTotalWeight float64
	var grandTotalSellerPrice float64
	var grandTotalBuyerPrice float64

	for fishType, orders := range fishMap {
		var totalWeight float64
		var totalSellerPrice float64
		var totalBuyerPrice float64

		for _, order := range orders {
			for _, item := range order.Items {
				if item.Name == fishType {

					catchDetails, ok := catchDetailsMap[item.CatchId]
					if !ok {
						catchDetails = entity.CatchEntity{}
					}

					values := []string{
						item.Name,
						fmt.Sprintf("%.2f", item.Weight),
						item.TagNumber,
						order.CreatedAt.Format("2/1/2006"),
						order.Buyer.Name,
						fmt.Sprintf("$%.2f", catchDetails.SellerPricePerLbs),
						fmt.Sprintf("$%.2f", item.PricePerLbs),
						fmt.Sprintf("$%.2f", catchDetails.SellerTotalPrice),
						fmt.Sprintf("$%.2f", item.Price),
					}

					for col, value := range values {
						cell := fmt.Sprintf("%s%d", columnNumberToName(col+1), row)
						f.SetCellValue(sheetName, cell, value)
						if len(value)+2 > maxWidths[col] {
							maxWidths[col] = len(value) + 2
						}
					}

					totalWeight += item.Weight
					totalSellerPrice += catchDetails.SellerTotalPrice
					totalBuyerPrice += item.Price
					row++
				}
			}
		}

		totalLabel := fmt.Sprintf("Total %s", fishType)
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), totalLabel)
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), boldStyle)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), fmt.Sprintf("%.2f", totalWeight))
		f.SetCellStyle(sheetName, fmt.Sprintf("B%d", row), fmt.Sprintf("B%d", row), boldStyle)
		f.SetCellValue(sheetName, fmt.Sprintf("H%d", row), fmt.Sprintf("$%.2f", totalSellerPrice))
		f.SetCellStyle(sheetName, fmt.Sprintf("H%d", row), fmt.Sprintf("H%d", row), boldStyle)
		f.SetCellValue(sheetName, fmt.Sprintf("I%d", row), fmt.Sprintf("$%.2f", totalBuyerPrice))
		f.SetCellStyle(sheetName, fmt.Sprintf("I%d", row), fmt.Sprintf("I%d", row), boldStyle)

		grandTotalWeight += totalWeight
		grandTotalSellerPrice += totalSellerPrice
		grandTotalBuyerPrice += totalBuyerPrice
		row++
		row++
	}

	totalLabel := "Grand Total"
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), totalLabel)
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), boldStyle)
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row), greyFillStyle)
	f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), fmt.Sprintf("%.2f", grandTotalWeight))
	f.SetCellStyle(sheetName, fmt.Sprintf("B%d", row), fmt.Sprintf("B%d", row), boldStyle)
	f.SetCellStyle(sheetName, fmt.Sprintf("B%d", row), fmt.Sprintf("G%d", row), greyFillStyle)
	f.SetCellValue(sheetName, fmt.Sprintf("G%d", row), fmt.Sprintf("$%.2f", grandTotalSellerPrice))
	f.SetCellStyle(sheetName, fmt.Sprintf("G%d", row), fmt.Sprintf("G%d", row), boldStyle)
	f.SetCellStyle(sheetName, fmt.Sprintf("G%d", row), fmt.Sprintf("G%d", row), greyFillStyle)
	f.SetCellValue(sheetName, fmt.Sprintf("I%d", row), fmt.Sprintf("$%.2f", grandTotalBuyerPrice))
	f.SetCellStyle(sheetName, fmt.Sprintf("I%d", row), fmt.Sprintf("I%d", row), boldStyle)
	f.SetCellStyle(sheetName, fmt.Sprintf("I%d", row), fmt.Sprintf("G%d", row), greyFillStyle)

	row++

	for i, width := range maxWidths {
		err := f.SetColWidth(sheetName, columnNumberToName(i+1), columnNumberToName(i+1), float64(width))
		if err != nil {
			fmt.Println(err)
		}
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}

	return &buf, nil
}

func columnNumberToName(n int) string {
	result := ""
	for n > 0 {
		n--
		result = string(rune('A'+n%26)) + result
		n /= 26
	}
	return result
}
