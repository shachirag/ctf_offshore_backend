package utils

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/aws/aws-sdk-go-v2/service/ses/types"
)

var (
	subject3 = aws.String("Seller Request")
)

func SendSellerRequestEmail(sesClient *ses.Client, to []string, adminName string, sellerName string, sellerEmail string, businessName string, location string) (*ses.SendEmailOutput, error) {
	input := &ses.SendEmailInput{
		Destination: &types.Destination{
			ToAddresses: to,
		},
		Message: &types.Message{
			Body: &types.Body{
				Html: &types.Content{
					Data:    SellerRequestEmailBodyHtml(adminName, sellerName, sellerEmail, businessName, location),
					Charset: charSet,
				},
				Text: &types.Content{
					Data:    SellerRequestEmailBodyText(adminName),
					Charset: charSet,
				},
			},
			Subject: &types.Content{
				Data:    subject3,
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
