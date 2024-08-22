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

	for cursor.Next(ctx) {
		var orderData entity.OrderEntity
		if err := cursor.Decode(&orderData); err != nil {
			return nil, gqlerror.Errorf("Failed to decode orders")
		}
		orders = append(orders, orderData)
	}

	fileBuffer, err := createExcelFile(orders)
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

func createExcelFile(orders []entity.OrderEntity) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	sheetName := "Sheet1"
	f.NewSheet(sheetName)

	if len(orders) == 0 {
		return nil, fmt.Errorf("no orders to export")
	}

	headers := []string{"Fish Type", "Weight (lbs)", "Tag Number", "Date", "Buyer Name", "Buyer Price", "Total"}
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

	maxWidths := []int{15, 15, 15, 15, 25, 15, 15}

	fishMap := make(map[string][]entity.OrderEntity)
	for _, order := range orders {
		for _, item := range order.Items {
			fishMap[item.Name] = append(fishMap[item.Name], order)
		}
	}

	row := emptyRow + 1
	var grandTotalWeight float64
	var grandTotalPrice float64

	for fishType, orders := range fishMap {
		var totalWeight float64
		var totalPrice float64

		for _, order := range orders {
			for _, item := range order.Items {
				if item.Name == fishType {
					values := []string{
						item.Name,
						fmt.Sprintf("%.2f", item.Weight),
						item.TagNumber,
						order.CreatedAt.Format("2/1/2006"),
						order.Buyer.Name,
						fmt.Sprintf("$%.2f", item.Price),
						fmt.Sprintf("$%.2f", item.Weight*item.Price),
					}

					for col, value := range values {
						cell := fmt.Sprintf("%s%d", columnNumberToName(col+1), row)
						f.SetCellValue(sheetName, cell, value)
						if len(value)+2 > maxWidths[col] {
							maxWidths[col] = len(value) + 2
						}
					}

					totalWeight += item.Weight
					totalPrice += item.Weight * item.Price
					row++
				}
			}
		}

		totalLabel := fmt.Sprintf("Total %s", fishType)
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), totalLabel)
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), boldStyle)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), fmt.Sprintf("%.2f", totalWeight))
		f.SetCellStyle(sheetName, fmt.Sprintf("B%d", row), fmt.Sprintf("B%d", row), boldStyle)
		f.SetCellValue(sheetName, fmt.Sprintf("G%d", row), fmt.Sprintf("$%.2f", totalPrice))
		f.SetCellStyle(sheetName, fmt.Sprintf("G%d", row), fmt.Sprintf("G%d", row), boldStyle)

		grandTotalWeight += totalWeight
		grandTotalPrice += totalPrice
		row++
		row++
	}

	totalLabel := "Total"
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), totalLabel)
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), boldStyle)
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row), greyFillStyle)
	f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), fmt.Sprintf("%.2f", grandTotalWeight))
	f.SetCellStyle(sheetName, fmt.Sprintf("B%d", row), fmt.Sprintf("B%d", row), boldStyle)
	f.SetCellStyle(sheetName, fmt.Sprintf("B%d", row), fmt.Sprintf("G%d", row), greyFillStyle)
	f.SetCellValue(sheetName, fmt.Sprintf("G%d", row), fmt.Sprintf("$%.2f", grandTotalPrice))
	f.SetCellStyle(sheetName, fmt.Sprintf("G%d", row), fmt.Sprintf("G%d", row), boldStyle)
	f.SetCellStyle(sheetName, fmt.Sprintf("G%d", row), fmt.Sprintf("G%d", row), greyFillStyle)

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
