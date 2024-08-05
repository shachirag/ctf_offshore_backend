package utils

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/aws/aws-sdk-go-v2/service/ses/types"
)

var (
	subject8 = aws.String("Order Update")
)

func SendOrderDeliveryEmail(sesClient *ses.Client, to string, buyerName string, orderNumber string, deliveryDate string, deliveryStartTime string, deliveryEndTime string, productsName []string, itemQuantities []float64) (*ses.SendEmailOutput, error) {
	input := &ses.SendEmailInput{
		Destination: &types.Destination{
			ToAddresses: []string{
				to,
			},
		},
		Message: &types.Message{
			Body: &types.Body{
				Html: &types.Content{
					Data:    OrderDeliveryEmailBodyHtml(buyerName, orderNumber, deliveryDate, deliveryStartTime, deliveryEndTime, productsName, itemQuantities),
					Charset: charSet,
				},
				Text: &types.Content{
					Data:    OrderDeliveryEmailBodyText(buyerName),
					Charset: charSet,
				},
			},
			Subject: &types.Content{
				Data:    subject8,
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
