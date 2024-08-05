package utils

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
)

func OrderDeliveryEmailBodyText(name string) *string {
	s := fmt.Sprintf(`## Order Update

Order details mentioned below.

<strong style="font-size: 130%%">%v</strong>

If you didn’t request this, you can ignore this email.

Thanks,
***Ctf OffShore***`, name)

	return aws.String(s)
}

func OrderDeliveryEmailBodyHtml(buyerName string, orderNumber string, deliveryDate string, deliveryStartTime string, deliveryEndTime string, productsNames []string, itemQuantites []float64) *string {

	var products []string
	for i := range productsNames {
		products = append(products, fmt.Sprintf("%s (%.1flbs)", productsNames[i], itemQuantites[i]))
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
          <h2 style="margin-bottom: 0">Order Delivered - CTF Offshore</h2>
        </td>
      </tr>
      <tr>
        <td colspan="2" style="padding: 10px">
          <p>Dear [Customer's Name],</p>
          <p>We are pleased to inform you that your order has been successfully delivered!</p>
          <p><b>Order Details:</b></p>
          <p>
            <ul>
              <li><b>Order Number:</b> [Order Number]</li>
              <li><b>Product(s):</b> [List of Products Ordered]</li>
              <li><b>Delivery Date:</b> [Actual Delivery Date]</li>
              <li><b>Delivery Time:</b> [Actual Delivery Time]</li>
            </ul>
          </p>
          <p>
            We hope everything meets your expectations. If you have any concerns or questions about your order, please do not hesitate to reach out to our customer service team.
          </p>
          <p>Thank you for shopping with CTF Offshore. We look forward to serving you again!</p>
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
	s = strings.ReplaceAll(s, "[List of Products Ordered]", productList)
	s = strings.ReplaceAll(s, "[Actual Delivery Date]", deliveryDate)
	s = strings.ReplaceAll(s, "[Actual Delivery Time]", deliveryTime)
	str := aws.String(s)
	return str
}
