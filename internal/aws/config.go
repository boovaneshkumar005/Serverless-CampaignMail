package awsconfig

import (
	"context"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
)

// Load returns an AWS config that automatically points to LocalStack
// when ENVIRONMENT=local, and to real AWS in production.
// Your business logic never needs to know the difference.
func Load(ctx context.Context) (aws.Config, error) {
	if os.Getenv("ENVIRONMENT") == "local" {
		// LocalStack runs all AWS services on a single endpoint.
		// It accepts any fake credentials — auth is not enforced locally.
		return config.LoadDefaultConfig(ctx,
			config.WithRegion("ap-south-1"),
			config.WithCredentialsProvider(
				credentials.NewStaticCredentialsProvider("test", "test", ""),
			),
			config.WithEndpointResolverWithOptions(
				aws.EndpointResolverWithOptionsFunc(
					func(service, region string, options ...interface{}) (aws.Endpoint, error) {
						return aws.Endpoint{
							URL:               "http://localstack:4566",
							HostnameImmutable: true,
						}, nil
					},
				),
			),
		)
	}

	// Production — uses Lambda's IAM role automatically, no credentials needed
	return config.LoadDefaultConfig(ctx,
		config.WithRegion("ap-south-1"),
	)
}
