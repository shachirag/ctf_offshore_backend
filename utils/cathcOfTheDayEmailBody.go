package utils

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
)

func CatchOfTheDayEmailBodyText(name string) *string {
	s := fmt.Sprintf(`## Catch of the day

Catch detail mentioned below.

<strong style="font-size: 130%%">%v</strong>

If you didn’t request this, you can ignore this email.

Thanks,
***Ctf OffShore***`, name)

	return aws.String(s)
}

func CatchOfTheDayEmailBodyHtml(adminName string, sellerName string, fishSpecies string, weight float64, location string, adminLocalTimes map[string]string) *string {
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
          <h2 style="margin-bottom: 0">
            New "Catch of the Day" Submission on CTF Offshore
          </h2>
        </td>
      </tr>
      <tr>
        <td colspan="2" style="padding: 10px">
          <p>Hello [Admin's Name],</p>
          <p>A new "Catch of the Day" has been submitted by a seller on CTF Offshore.</p>
          <p><b>Details of the Catch:</b></p>
          <p>
            <ul>
              <li><b>Seller:</b> [Seller's Name]</li>
              <li><b>Species:</b> [Fish Species]</li>
              <li><b>Weight:</b> [Weight] lbs</li>
              <li><b>Location:</b> [Location]</li>
              <li><b>Date:</b> [Date]</li>
            </ul>
          </p>
          <p>Please review the submission and ensure that all details are accurate and complete.</p>
          <p>
            Best Regards,<br />
            <b>The CTF Offshore System</b>
          </p>
        </td>
      </tr>
      <tr>
        <td
          colspan="2"
          style="text-align: center; padding: 15px; background-color: #f4f4f4"
        >
          <p>
            This is a notification email from <b>The CTF Offshore System</b>. Please do not
            reply to this email.
          </p>
        </td>
      </tr>
    </table>
  </body>
</html>
`
	localTimesHtml := buildLocalTimesHtml(adminLocalTimes)
	s = strings.ReplaceAll(s, "[Admin's Name]", adminName)
	s = strings.ReplaceAll(s, "[Seller's Name]", sellerName)
	s = strings.ReplaceAll(s, "[Fish Species]", fishSpecies)
	s = strings.ReplaceAll(s, "[Weight]", fmt.Sprintf("%.2f", weight))
	s = strings.ReplaceAll(s, "[Location]", location)
	s = strings.ReplaceAll(s, "[Date]", adminLocalTimes[adminName]) // Assuming you pass the local time for each admin
	s = strings.ReplaceAll(s, "%s", localTimesHtml)

	str := aws.String(s)
	return str
}

func buildLocalTimesHtml(adminLocalTimes map[string]string) string {
	var builder strings.Builder
	for adminEmail, localTime := range adminLocalTimes {
		builder.WriteString(fmt.Sprintf("<li><b>%s:</b> %s</li>", adminEmail, localTime))
	}
	return builder.String()
}
