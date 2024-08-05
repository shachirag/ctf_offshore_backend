package utils

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
)

func OrderPlacedEmailBodyText(name string) *string {
	s := fmt.Sprintf(`## Order Update

Order details mentioned below.

<strong style="font-size: 130%%">%v</strong>

If you didn’t request this, you can ignore this email.

Thanks,
***Ctf OffShore***`, name)

	return aws.String(s)
}

func OrderPlacedEmailBodyHtml(buyerName string, orderNumber string, totalAmount float64, deliveryDate string, deliveryStartTime string, deliveryEndTime string, productNames []string, itemQuantites []float64) *string {

	var products []string
	for i := range productNames {
		products = append(products, fmt.Sprintf("%s (%.1flbs)", productNames[i], itemQuantites[i]))
	}

	productList := strings.Join(products, ", ")

	deliveryTime := fmt.Sprintf("%s - %s", deliveryStartTime, deliveryEndTime)

	s := `<!DOCTYPE html>
<html lang="en">
  <head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title></title>
    <style>
      body {
        font-family: Arial, sans-serif;
        line-height: 1.6;
        margin: 0;
        padding: 0;
      }

      table {
        width: 100%;
        max-width: 600px;
        margin: 0 auto;
      }

      th,
      td {
        padding: 10px;
        text-align: left;
        border-bottom: 1px solid #ddd;
      }

      th {
        background-color: #4caf50;
        color: white;
      }
    </style>
  </head>

  <body>
    <table>
      <tr>
        <td style="border: none">
          <h2 style="margin-bottom: 0">Order Confirmation - CTF Offshore</h2>
        </td>
      </tr>
      <tr>
        <td colspan="2" style="padding: 10px">
          <p>Dear [Customer's Name],</p>
          <p>Thank you for placing your order with CTF Offshore. We are excited to fulfill your request and provide you with the best products.</p>
          <p><b>Order Details:</b></p>
          <p>
            <ul>
              <li><b>Order Number:</b> [Order Number]</li>
              <li><b>Product(s):</b> [List of Products Ordered]</li>
              <li><b>Total Amount:</b> $[Total Amount]</li>
            </ul>
          </p>
          <p><b>Delivery Information:</b></p>
          <p>
            <ul>
              <li><b>Requested Delivery Date:</b> [Estimated Delivery Date]</li>
              <li><b>Estimated Delivery Time:</b> [Estimated Delivery Time Window]</li>
            </ul>
          </p>
          <p>
            If you have any questions or need to make changes to your order, please contact our customer service team.
          </p>
          <p>Thank you for choosing CTF Offshore!</p>
          <p>
            Best Regards,<br />
            <b>CTF Offshore</b>
          </p>
        </td>
      </tr>
      <tr>
        <td
          colspan="2"
          style="text-align: center; padding: 15px; background-color: #f4f4f4"
        >
          <p>
            This is a notification email from <b>CTF Offshore</b>. Please do not
            reply to this email.
          </p>
        </td>
      </tr>
    </table>
  </body>
</html>
`
	s = strings.ReplaceAll(s, "[Customer's Name]", buyerName)
	s = strings.ReplaceAll(s, "[Order Number]", orderNumber)
	s = strings.ReplaceAll(s, "[Total Amount]", fmt.Sprintf("%.2f", totalAmount))
	s = strings.ReplaceAll(s, "[Estimated Delivery Date]", deliveryDate)
	s = strings.ReplaceAll(s, "[Estimated Delivery Time Window]", deliveryTime)
	s = strings.ReplaceAll(s, "[List of Products Ordered]", productList)
	str := aws.String(s)
	return str
}
