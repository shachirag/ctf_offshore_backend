package utils

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/aws/aws-sdk-go-v2/service/ses/types"
)

var (
	subject2 = aws.String("Catch of the day")
)

func SendCatchOfTheDayEmail(sesClient *ses.Client, to []string, adminName string, sellerName string, fishSpecies string, weight float64, location string, adminLocalTimes []string) (*ses.SendEmailOutput, error) {
	inputs := make([]*ses.SendEmailInput, len(to))
	for i, email := range to {
		inputs[i] = &ses.SendEmailInput{
			Destination: &types.Destination{
				ToAddresses: []string{email},
			},
			Message: &types.Message{
				Body: &types.Body{
					Html: &types.Content{
						Data:    CatchOfTheDayEmailBodyHtml(adminName, sellerName, fishSpecies, weight, location, adminLocalTimes[i]),
						Charset: charSet,
					},
					Text: &types.Content{
						Data:    CatchOfTheDayEmailBodyText(adminName),
						Charset: charSet,
					},
				},
				Subject: &types.Content{
					Data:    subject2,
					Charset: charSet,
				},
			},
			Source: aws.String(fmt.Sprintf("%s <%s>", senderName, senderEmail)),
		}
	}

	for _, input := range inputs {
		_, err := sesClient.SendEmail(context.Background(), input)
		if err != nil {
			fmt.Printf("Failed to send email: %v\n", err)
			return nil, err
		}
	}

	return nil, nil
}
