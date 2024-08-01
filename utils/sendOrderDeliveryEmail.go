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

func SendOrderDeliveryEmail(sesClient *ses.Client, to string, buyerName string, orderNumber string, deliveryDate string, deliveryTime string, productsName []string) (*ses.SendEmailOutput, error) {
	input := &ses.SendEmailInput{
		Destination: &types.Destination{
			ToAddresses: []string{
				to,
			},
		},
		Message: &types.Message{
			Body: &types.Body{
				Html: &types.Content{
					Data:    OrderDeliveryEmailBodyHtml(buyerName, orderNumber, deliveryDate, deliveryTime, productsName),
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
		Source: sender,
	}

	result, err := sesClient.SendEmail(context.Background(), input)
	if err != nil {
		fmt.Printf("Failed to send email to %s: %v\n", to, err)
		return nil, err
	}
	return result, nil
}
