package utils

import (
	"context"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/aws/aws-sdk-go-v2/service/ses/types"
)

var (
	senderEmail = os.Getenv("SENDER_EMAIL")
	charSet     = aws.String("UTF-8")
	sender      = aws.String(senderEmail)
	senderName  = "Ctf Offshore"
	subject     = aws.String("OTP for reset password")
)

func SendEmail(sesClient *ses.Client, to string, link string, name string) (*ses.SendEmailOutput, error) {
	input := &ses.SendEmailInput{
		Destination: &types.Destination{
			ToAddresses: []string{
				to,
			},
		},
		Message: &types.Message{
			Body: &types.Body{
				Html: &types.Content{
					Data:    OtpEmailBodyHtml(link, name),
					Charset: charSet,
				},
				Text: &types.Content{
					Data:    OtpEmailBodyText(link),
					Charset: charSet,
				},
			},
			Subject: &types.Content{
				Data:    subject,
				Charset: charSet,
			},
		},
		Source: aws.String(fmt.Sprintf("%s <%s>", senderName, senderEmail)),
	}

	result, err := sesClient.SendEmail(context.Background(), input)
	if err != nil {
		fmt.Printf("Failed to send email to %s: %v\n", to, err)
		return nil, err
	}
	return result, nil
}
