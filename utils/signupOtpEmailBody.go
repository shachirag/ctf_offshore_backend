package utils

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
)

func SignupOtpEmailBodyText(otp string) *string {
	s := fmt.Sprintf(`## Otp for Reset Password

Please use the 6-digit OTP below to reset your password.

<strong style="font-size: 130%%">%v</strong>

If you didn’t request this, you can ignore this email.

Thanks,
***Ctf OffShore***`, otp)

	return aws.String(s)
}

func SignupOtpEmailBodyHtml(otp string, name string) *string {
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
            Verify Your Email for CTF Offshore Sign-Up
          </h2>
        </td>
      </tr>
      <tr>
        <td colspan="2" style="padding: 10px">
          <p>Dear [Recipient's Name],</p>
          <p>Thank you for choosing to sign up with CTF Offshore!</p>

          <p>
            To complete your registration, please verify your email address by
            entering the One-Time Password (OTP) provided below:
          </p>
          <p>Your OTP Code: [OTP Code]</p>
          <p>This code is valid for the next 10 minutes.</p>
          <p>
            If you did not initiate this sign-up, please ignore this email or contact our support team immediately.
          </p>
          <p>
            Best Regards,<br />
            <b>The CTF Offshore Team  </b>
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
	s = strings.ReplaceAll(s, "[Recipient's Name]", name)
	s = strings.ReplaceAll(s, "[OTP Code]", otp)
	str := aws.String(s)
	return str
}
