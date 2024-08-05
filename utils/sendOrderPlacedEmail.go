package utils

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/aws/aws-sdk-go-v2/service/ses/types"
)

var (
	subject7 = aws.String("Order Update")
)

func SendOrderPlacedEmail(sesClient *ses.Client, to string, buyerName string, orderNumber string, totalAmount float64, deliveryDate string, deliveryStartTime string, deliveryEndTime string, productNames []string, itemQuantites []float64) (*ses.SendEmailOutput, error) {
	input := &ses.SendEmailInput{
		Destination: &types.Destination{
			ToAddresses: []string{
				to,
			},
		},
		Message: &types.Message{
			Body: &types.Body{
				Html: &types.Content{
					Data:    OrderPlacedEmailBodyHtml(buyerName, orderNumber, totalAmount, deliveryDate, deliveryStartTime, deliveryEndTime, productNames, itemQuantites),
					Charset: charSet,
				},
				Text: &types.Content{
					Data:    OrderPlacedEmailBodyText(buyerName),
					Charset: charSet,
				},
			},
			Subject: &types.Content{
				Data:    subject7,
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
