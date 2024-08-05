package utils

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/aws/aws-sdk-go-v2/service/ses/types"
)

var (
	subject5 = aws.String("Catch Accepted")
)

func SendAcceptedCatchEmail(sesClient *ses.Client, to string, sellerName string, catchDate string, fishSpecies string, location string, weight float64) (*ses.SendEmailOutput, error) {
	input := &ses.SendEmailInput{
		Destination: &types.Destination{
			ToAddresses: []string{
				to,
			},
		},
		Message: &types.Message{
			Body: &types.Body{
				Html: &types.Content{
					Data:    CatchAcceptedEmailBodyHtml(sellerName, catchDate, fishSpecies, location, weight),
					Charset: charSet,
				},
				Text: &types.Content{
					Data:    CatchAcceptedEmailBodyText(sellerName),
					Charset: charSet,
				},
			},
			Subject: &types.Content{
				Data:    subject5,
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
