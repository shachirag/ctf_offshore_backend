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

func SendCatchOfTheDayEmail(sesClient *ses.Client, to []string, adminName string, sellerName string, fishSpecies string, weight float64, location string, adminLocalTimes map[string]string) (*ses.SendEmailOutput, error) {
	input := &ses.SendEmailInput{
		Destination: &types.Destination{
			ToAddresses: to,
		},
		Message: &types.Message{
			Body: &types.Body{
				Html: &types.Content{
					Data:    CatchOfTheDayEmailBodyHtml(adminName, sellerName, fishSpecies, weight, location, adminLocalTimes),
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

	result, err := sesClient.SendEmail(context.Background(), input)
	if err != nil {
		fmt.Printf("Failed to send email to %s: %v\n", to, err)
		return nil, err
	}
	return result, nil
}
