package utils

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/aws/aws-sdk-go-v2/service/ses/types"
)

var (
	// senderEmail = os.Getenv("SENDER_EMAIL")
	charSet = aws.String("UTF-8")
	sender  = aws.String("mail@ctfoffshore.com")
	subject = aws.String("OTP for reset password")
)

func SendEmail(sesClient *ses.Client, to string, link string) (*ses.SendEmailOutput, error) {
	input := &ses.SendEmailInput{
		Destination: &types.Destination{
			ToAddresses: []string{
				to,
			},
		},
		Message: &types.Message{
			Body: &types.Body{
				Html: &types.Content{
					Data:    aws.String("Hello My Name is chirag sharma"),
					Charset: charSet,
				},
				// Text: &types.Content{
				// 	Data:    OtpEmailBodyText(link),
				// 	Charset: charSet,
				// },

				Text: &types.Content{
					Data:    aws.String("Hello My Name is chirag sharma"),
					Charset: charSet,
				},
			},
			Subject: &types.Content{
				Data:    subject,
				Charset: charSet,
			},
		},
		Source: sender,
	}

	result, err := sesClient.SendEmail(context.Background(), input)
	if err != nil {
		fmt.Printf("Failed to send email to %s: %v\n", to, err)
		return nil, err
	}
	return result, nil
}
