package utils

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
)

func CatchAcceptedEmailBodyText(name string) *string {
	s := fmt.Sprintf(`## Catch Accepted

Catch details mentioned below.

<strong style="font-size: 130%%">%v</strong>

If you didn’t request this, you can ignore this email.

Thanks,
***Ctf OffShore***`, name)

	return aws.String(s)
}

func CatchAcceptedEmailBodyHtml(sellerName string, catchDate string, fishSpecies string, location string, weight float64) *string {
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
          <h2 style="margin-bottom: 0">Catch Accepted by Admin - CTF Offshore</h2>
        </td>
      </tr>
      <tr>
        <td colspan="2" style="padding: 10px">
          <p>Dear [Seller's Name],</p>
          <p>We are pleased to inform you that your recent catch submission has been accepted by our admin team at CTF Offshore.</p>
          <p><b>Catch Details:</b></p>
          <p>
            <ul>
              <li><b>Date:</b> [Catch Date]</li>
              <li><b>Species:</b> [Fish Species]</li>
              <li><b>Weight:</b> [Weight]&nbsp lbs</li>
              <li><b>Location:</b> [Location]</li>
            </ul>
          </p>
          <p>
            Thank you for your contribution and dedication. If you have any questions or need further assistance, please feel free to contact us.
          </p>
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
	s = strings.ReplaceAll(s, "[Seller's Name]", sellerName)
	s = strings.ReplaceAll(s, "[Catch Date]", catchDate)
	s = strings.ReplaceAll(s, "[Fish Species]", fishSpecies)
	s = strings.ReplaceAll(s, "[Weight]", fmt.Sprintf("%.2f", weight))
	s = strings.ReplaceAll(s, "[Location]", location)
	str := aws.String(s)
	return str
}
