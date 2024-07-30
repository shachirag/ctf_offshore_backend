package utils

import (
	"fmt"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
)

func SubadminPasswordEmailBodyText(password string) *string {
	s := fmt.Sprintf(`## Subadmin Password

Please use the password below for login.

<strong style="font-size: 130%%">%v</strong>

If you didn’t request this, you can ignore this email.

Thanks,
***Ctf OffShore***`, password)

	return aws.String(s)
}

func SubadminPasswordEmailBodyHtml(email string, password string, name string) *string {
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
            Welcome to CTF Offshore - Sub-Admin Account Created
          </h2>
        </td>
      </tr>
      <tr>
        <td colspan="2" style="padding: 10px">
          <p>Dear [Sub-Admin's Name],</p>
          <p>We are pleased to inform you that you have been appointed as a sub-admin 
            on CTF Offshore. To facilitate your access, we have created an account for you. 
            Please find your account details below:</p>
          <p><b>Account Details:</b></p>
          <p>
            <ul>
              <li><b>Email:</b> [Sub-Admin's Email]</li>
              <li><b>Temporary Password:</b> [Temporary Password]</li>
            </ul>
          </p>
          <p><b>Login URL:</b>  <a href="" style="text-decoration: none;">[Login URL]</a></p>
          <p>To ensure circumspection in handling your new responsibilities, please follow these steps to secure your account:</p>
          <ul style="list-style: none; padding: 0  0 0 25px;">
            <li>1. Click on the login URL provided above.</li>
            <li>2. Log in using your email and the temporary password.</li>
            <li>3. Upon logging in, navigate to the "Account Settings" or "Profile" section.</li>
            <li>4. Select "Change Password" and set a new, secure password. We recommend choosing a
                 password that is strong and unique, consisting of a 
                combination of letters, numbers, and special characters</li>
          </ul>
          <p>Your diligent attention to maintaining the security and confidentiality of your account is
             crucial. Should you encounter any issues or require assistance,
             please do not hesitate to reach out to our support team.</p>
             <p>We look forward to your valuable contributions.</p>
          <p>
            Best Regards,<br />
            <b>The CTF Offshore Team</b>
          </p>
        </td>
      </tr>
      <tr>
        <td
          colspan="2"
          style="text-align: center; padding: 15px; background-color: #f4f4f4"
        >
          <p>
            This is a notification email from <b>The CTF Offshore Team</b>. Please do not
            reply to this email.
          </p>
        </td>
      </tr>
    </table>
  </body>
</html>
`
	s = strings.ReplaceAll(s, "[Sub-Admin's Name]", name)
	s = strings.ReplaceAll(s, "[Sub-Admin's Email]", email)
	s = strings.ReplaceAll(s, "[Temporary Password]", password)
	s = strings.ReplaceAll(s, "[Login URL]", os.Getenv("ADMIN_PANNEL_URL"))
	str := aws.String(s)
	return str
}
