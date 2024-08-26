package fishinventory
 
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
    "go.mongodb.org/mongo-driver/mongo/options"
)
 
func ExportFishInventories(ctx context.Context, db *database.DB) (*model.ExportOrderResponse, error) {
    orderColl := db.GetCollection("catch")
 
    filter := bson.M{
        "status":    "approved",
        "isDeleted": false,
    }
 
    var catches []entity.CatchEntity
    var catchIds []primitive.ObjectID
    var sellerIDs []primitive.ObjectID
 
    cursor, err := orderColl.Find(ctx, filter)
    if err != nil {
        return nil, gqlerror.Errorf("Failed to get orders")
    }
 
    defer cursor.Close(ctx)
 
    for cursor.Next(ctx) {
        var catchData entity.CatchEntity
        if err := cursor.Decode(&catchData); err != nil {
            return nil, gqlerror.Errorf("Failed to decode orders")
        }
        catchIds = append(catchIds, catchData.Id)
 
        soldFishIds, err := CheckIfFishIsSold(ctx, db, catchIds)
        if err != nil {
            return nil, gqlerror.Errorf("Failed to get orders")
        }
        if len(soldFishIds) > 0 && utils.Contains(soldFishIds, catchData.Id) {
            continue
        }
 
        sellerIDs = append(sellerIDs, catchData.SellerID)
        catches = append(catches, catchData)
    }
 
    sellerMap, err := GetAllSellerBySellerIds(ctx, db, sellerIDs)
    if err != nil {
        return nil, gqlerror.Errorf("Failed to get sellers")
    }
 
    fileBuffer, err := createExcelFile(catches, sellerMap)
    if err != nil {
        return nil, gqlerror.Errorf("Failed to create excel file")
    }
 
    fileName := "fishInventoryExcelFile.xlsx"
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
func CheckIfFishIsSold(ctx context.Context, db *database.DB, catchIds []primitive.ObjectID) ([]primitive.ObjectID, error) {
    orderColl := db.GetCollection("order")
 
    filter := bson.M{
        "items.catchId": bson.M{
            "$in": catchIds,
        },
    }
 
    projection := bson.M{"items.catchId": 1}
 
    cursor, err := orderColl.Find(ctx, filter, options.Find().SetProjection(projection))
    if err != nil {
        return nil, fmt.Errorf("failed to get orders: %w", err)
    }
    defer cursor.Close(ctx)
 
    var soldFishCatchIds []primitive.ObjectID
    for cursor.Next(ctx) {
        var orderData entity.OrderEntity
        if err := cursor.Decode(&orderData); err != nil {
            return nil, fmt.Errorf("failed to decode orders: %w", err)
        }
 
        for _, item := range orderData.Items {
            if utils.Contains(catchIds, item.CatchId) {
                soldFishCatchIds = append(soldFishCatchIds, item.CatchId)
            }
        }
    }
 
    return soldFishCatchIds, nil
}
 
func createExcelFile(catches []entity.CatchEntity, sellerMap map[primitive.ObjectID][]string) (*bytes.Buffer, error) {
    f := excelize.NewFile()
    sheetName := "Sheet1"
    f.NewSheet(sheetName)
 
    if len(catches) == 0 {
        return nil, fmt.Errorf("no catches to export")
    }
 
    headers := []string{"Fish Type", "Weight (lbs)", "Tag Number", "Date", "Seller Name", "Seller Price", "Total"}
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
 
    fishMap := make(map[string][]entity.CatchEntity)
 
    for _, catchData := range catches {
        fishMap[catchData.Species.Name] = append(fishMap[catchData.Species.Name], catchData)
    }
 
    row := emptyRow + 1
    var grandTotalWeight float64
    var grandTotalPrice float64
 
    for fishType, catches := range fishMap {
        var totalWeight float64
        var totalPrice float64
 
        for _, catchDetails := range catches {
            if catchDetails.Species.Name == fishType {
                sellerName, found := sellerMap[catchDetails.SellerID]
                if !found {
                    sellerName = []string{"Unknown Seller"}
                }
 
                values := []string{
                    catchDetails.Species.Name,
                    fmt.Sprintf("%.2f", catchDetails.TotalWeight),
                    catchDetails.TagNumber,
                    catchDetails.CreatedAt.Format("2/1/2006"),
                    sellerName[0],
                    fmt.Sprintf("$%.2f", catchDetails.SellerTotalPrice),
                    fmt.Sprintf("$%.2f", catchDetails.TotalWeight*catchDetails.SellerTotalPrice),
                }
 
                for col, value := range values {
                    cell := fmt.Sprintf("%s%d", columnNumberToName(col+1), row)
                    f.SetCellValue(sheetName, cell, value)
                    if len(value)+2 > maxWidths[col] {
                        maxWidths[col] = len(value) + 2
                    }
                }
 
                totalWeight += catchDetails.TotalWeight
                totalPrice += catchDetails.TotalWeight * catchDetails.SellerTotalPrice
                row++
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
 
func GetAllSellerBySellerIds(ctx context.Context, db *database.DB, sellerIds []primitive.ObjectID) (map[primitive.ObjectID][]string, error) {
    orderColl := db.GetCollection("seller")
 
    filter := bson.M{
        "_id": bson.M{"$in": sellerIds},
    }
 
    var sellersName = make(map[primitive.ObjectID][]string)
    cursor, err := orderColl.Find(ctx, filter)
    if err != nil {
        return nil, gqlerror.Errorf("Failed to get orders")
    }
 
    defer cursor.Close(ctx)
 
    for cursor.Next(ctx) {
        var sellersData entity.SellerEntity
        if err := cursor.Decode(&sellersData); err != nil {
            return nil, gqlerror.Errorf("Failed to decode sellers")
        }
 
        sellersName[sellersData.Id] = append(sellersName[sellersData.Id], sellersData.SignUpInfo.Name)
    }
    return sellersName, nil
 
}