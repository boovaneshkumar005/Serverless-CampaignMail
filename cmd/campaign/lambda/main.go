package main

import (
	"github.com/aws/aws-lambda-go/lambda"

	campaign "campaign-mailer/cmd/campaign"
)

// main is the Lambda entrypoint.
// It simply registers the handler with the AWS Lambda runtime.
// All business logic lives in cmd/campaign/main.go (exported Handler).
func main() {
	lambda.Start(campaign.Handler)
}
