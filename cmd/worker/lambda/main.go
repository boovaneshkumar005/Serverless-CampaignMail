package main

import (
	"github.com/aws/aws-lambda-go/lambda"

	worker "campaign-mailer/cmd/worker"
)

// main is the Lambda entrypoint.
// It simply registers the handler with the AWS Lambda runtime.
func main() {
	lambda.Start(worker.Handler)
}