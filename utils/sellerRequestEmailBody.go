package utils

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
)

func SellerRequestEmailBodyText(name string) *string {
	s := fmt.Sprintf(`## Seller Request

Seller detail mentioned below.

<strong style="font-size: 130%%">%v</strong>

If you didn’t request this, you can ignore this email.

Thanks,
***Ctf OffShore***`, name)

	return aws.String(s)
}

func SellerRequestEmailBodyHtml(adminName string, sellerName string, sellerEmail string, businessName string, location string) *string {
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
            New Seller Request Received on CTF Offshore
          </h2>
        </td>
      </tr>
      <tr>
        <td colspan="2" style="padding: 10px">
          <p>Hello [Admin's Name],</p>
          <p>A new request has been submitted by an individual wishing to become a seller on CTF Offshore.</p>
          <p><b>Request Details:</b></p>
          <p>
            <ul>
              <li><b>Name:</b> [Applicant's Name]</li>
              <li><b>Email:</b> [Applicant's Email]</li>
              <li><b>Business Name:</b> [Business Name]</li>
              <li><b>Location:</b> [Location]</li>
            </ul>
          </p>
          <p>Please review the application and take the necessary steps to approve or decline the request.</p>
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
	s = strings.ReplaceAll(s, "[Admin's Name]", adminName)
	s = strings.ReplaceAll(s, "[Applicant's Name]", sellerName)
	s = strings.ReplaceAll(s, "[Applicant's Email]", sellerEmail)
	s = strings.ReplaceAll(s, "[Business Name]", businessName)
	s = strings.ReplaceAll(s, "[Location]", location)
	str := aws.String(s)
	return str
}
