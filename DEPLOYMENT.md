# Campaign Mailer - Deployment Guide

This guide covers all deployment options for the Campaign Mailer system, from local development to production AWS deployment.

## Table of Contents
- [Local Development](#local-development)
- [LocalStack Deployment](#localstack-deployment)
- [AWS Deployment](#aws-deployment)
- [CI/CD Pipeline](#cicd-pipeline)
- [Environment Configuration](#environment-configuration)
- [Troubleshooting](#troubleshooting)

## Local Development

### Prerequisites
- Go 1.21+
- Docker Desktop
- MongoDB (via Docker)

### Quick Start (Plain Go Server)
```bash
# 1. Start MongoDB
make docker-up

# 2. Copy environment file
cp .env.example .env.local

# 3. Edit .env.local with your values
# MONGO_URI=mongodb://localhost:27017
# SENDGRID_API_KEY=your_sendgrid_key
# SENDGRID_FROM_EMAIL=your@verified.email
# SENDGRID_SANDBOX=true

# 4. Start the server
make local
```

The server will start on `http://localhost:8080`

### SAM Local (Lambda Runtime Simulation)
```bash
# Build and start SAM local API
make sam-local
```

This runs your code in the official AWS Lambda Go runtime container.

### Testing the API
```bash
# Test campaign endpoint
curl -X POST http://localhost:8080/campaign \
  -H "Content-Type: application/json" \
  -d '{
    "template_name": "merry_christmas",
    "department": "Engineering"
  }'

# Expected response:
# {"success":true,"total_sent":2,"message":"Campaign queued successfully"}
```

### Available Email Templates
The system comes with pre-seeded email templates:

- `merry_christmas`: Holiday greeting email
- `team_lunch`: Team lunch invitation
- `welcome_new_employee`: Welcome message for new hires

### Environment Variables
```bash
# Copy and edit environment file
cp .env.example .env.local

# Required variables:
MONGO_URI=mongodb://localhost:27017
MONGO_DB=company
SENDGRID_API_KEY=SG.your_fake_key_for_testing
SENDGRID_FROM_EMAIL=test@company.com
SENDGRID_SANDBOX=true
ENVIRONMENT=local
```

## LocalStack Deployment

LocalStack provides a complete AWS environment on your local machine.

### Prerequisites
- Docker Desktop
- LocalStack CLI
- awscli-local

### Installation
```bash
# Install LocalStack CLI
pip install localstack

# Install awscli-local
pip install awscli-local
```

### Full LocalStack Setup
```bash
# Start LocalStack and MongoDB
make stack-up

# This will:
# - Start LocalStack container (with Lambda, API Gateway, SQS, SSM, S3)
# - Start MongoDB container
# - Build the Lambda binaries (orchestrator + worker)
# - Create S3 bucket for deployment
# - Deploy Lambda functions (orchestrator + worker)
# - Create API Gateway
# - Create SQS queue for email jobs
# - Set up SSM parameters
```

### Architecture in LocalStack
The LocalStack deployment mirrors the production queue-based fan-out architecture:

- **Orchestrator Lambda**: Receives API requests, fetches templates, queues email jobs
- **Worker Lambda**: Processes SQS messages, sends individual emails
- **SQS Queue**: Buffers email jobs between orchestrator and workers
- **API Gateway**: Exposes the campaign endpoint

### Testing with LocalStack
```bash
# Get the API endpoint
make api-url

# Send a test campaign
make test-send

# View logs
make logs

# List SSM parameters
make ssm-list
```

### Redeploying Changes
```bash
# After code changes
make redeploy
```

## AWS Deployment

### Prerequisites
- AWS CLI configured
- AWS SAM CLI
- Appropriate AWS permissions

### Required AWS Services
- Lambda (2 functions: orchestrator + worker)
- API Gateway
- SQS (Simple Queue Service)
- SSM Parameter Store
- CloudWatch Logs
- IAM

### Environment Setup

#### 1. Create SSM Parameters
```bash
# For dev environment
aws ssm put-parameter \
  --name /campaign/dev/mongo_uri \
  --value "mongodb+srv://username:password@cluster.mongodb.net/company" \
  --type SecureString \
  --region ap-south-1

aws ssm put-parameter \
  --name /campaign/dev/sendgrid_key \
  --value "SG.your_sendgrid_api_key_here" \
  --type SecureString \
  --region ap-south-1

# For prod environment
aws ssm put-parameter \
  --name /campaign/prod/mongo_uri \
  --value "mongodb+srv://username:password@cluster.mongodb.net/company" \
  --type SecureString \
  --region ap-south-1

aws ssm put-parameter \
  --name /campaign/prod/sendgrid_key \
  --value "SG.your_sendgrid_api_key_here" \
  --type SecureString \
  --region ap-south-1
```

#### 2. Deploy to Dev
```bash
make deploy-dev
```

#### 3. Deploy to Prod
```bash
make deploy-prod
```

### Post-Deployment Verification
```bash
# Get the API endpoint
aws cloudformation describe-stacks \
  --stack-name campaign-mailer-prod \
  --query 'Stacks[0].Outputs[?OutputKey==`ApiUrl`].OutputValue' \
  --output text

# Test the endpoint
curl -X POST https://your-api-id.execute-api.ap-south-1.amazonaws.com/Prod/campaign \
  -H "Content-Type: application/json" \
  -d '{
    "template_name": "merry_christmas",
    "department": "Engineering"
  }'
```

## CI/CD Pipeline

### GitHub Actions Setup

The project includes a GitHub Actions workflow (`.github/workflows/deploy.yml`) that:

- **On push to main**: Deploys orchestrator + worker Lambda functions to dev environment
- **Manual trigger**: Deploys orchestrator + worker Lambda functions to prod environment (requires approval)

The deployment creates:
- 2 Lambda functions (campaign-mailer + email-worker)
- 1 SQS queue (email-jobs)
- 1 API Gateway with /campaign endpoint
- Required IAM roles and policiesto prod environment (requires approval)

The deployment creates:
- 2 Lambda functions (campaign-mailer + email-worker)
- 1 SQS queue (email-jobs)
- 1 API Gateway with /campaign endpoint
- Required IAM roles and policies

### Required GitHub Secrets
Add these to your GitHub repository settings:

```
AWS_ACCESS_KEY_ID
AWS_SECRET_ACCESS_KEY
AWS_REGION=ap-south-1
```

### Workflow Triggers
```yaml
# Automatic dev deployment
on:
  push:
    branches: [ main ]

# Manual prod deployment
on:
  workflow_dispatch:
    inputs:
      environment:
        description: 'Environment to deploy to'
        required: true
        default: 'prod'
```

## Environment Configuration

### Environment Variables

| Variable | Description | Local | Dev | Prod |
|----------|-------------|-------|-----|------|
| `ENVIRONMENT` | Environment name | `local` | `dev` | `prod` |
| `MONGO_URI` | MongoDB connection | `mongodb://localhost:27017` | SSM | SSM |
| `MONGO_DB` | Database name | `company` | `company` | `company` |
| `SENDGRID_API_KEY` | SendGrid API key | fake | SSM | SSM |
| `SENDGRID_FROM_EMAIL` | Sender email | `test@company.com` | `hr@company.com` | `hr@company.com` |
| `SENDGRID_SANDBOX` | Sandbox mode | `true` | `false` | `false` |

### Environment Files

#### .env.local (Local Development)
```bash
ENVIRONMENT=local
MONGO_URI=mongodb://localhost:27017
MONGO_DB=company
SENDGRID_API_KEY=SG.fake_key_for_local_dev
SENDGRID_FROM_EMAIL=test@company.com
SENDGRID_SANDBOX=true
```

#### env.json (SAM Local)
```json
{
  "CampaignFunction": {
    "ENVIRONMENT": "local",
    "MONGO_URI": "mongodb://host.docker.internal:27017",
    "MONGO_DB": "company",
    "SENDGRID_API_KEY": "SG.fake_key",
    "SENDGRID_FROM_EMAIL": "test@company.com",
    "SENDGRID_SANDBOX": "true"
  }
}
```

## Troubleshooting

### Common Issues

#### MongoDB Connection Issues
```bash
# Check if MongoDB is running
docker ps | grep mongo

# Check MongoDB logs
docker logs campaign-mailer-mongo-1

# Test connection
mongosh mongodb://localhost:27017/company
```

#### LocalStack Issues
```bash
# Check LocalStack health
curl http://localhost:4566/_localstack/health

# Restart LocalStack
make stack-down
make stack-up
```

#### Lambda Deployment Issues
```bash
# Check CloudWatch logs
aws logs tail /aws/lambda/campaign-mailer-prod --region ap-south-1

# Check Lambda function
aws lambda get-function --function-name campaign-mailer-prod --region ap-south-1
```

#### API Gateway Issues
```bash
# Check API Gateway
aws apigateway get-rest-apis --region ap-south-1

# Test API directly
curl -X POST https://your-api-id.execute-api.ap-south-1.amazonaws.com/Prod/campaign \
  -H "Content-Type: application/json" \
  -d '{"subject":"test"}'
```

### Performance Tuning

#### Lambda Configuration
- Memory: 128MB (sufficient for most campaigns)
- Timeout: 30 seconds (adjust based on campaign size)
- Runtime: provided.al2

#### MongoDB Optimization
- Use connection pooling
- Index on `active` and `department` fields
- Consider read replicas for large employee databases

#### SendGrid Limits
- Free tier: 100 emails/day
- Paid plans: Higher limits
- Monitor usage in SendGrid dashboard

### Monitoring

#### CloudWatch Metrics
- Lambda invocation count
- Duration and errors
- API Gateway metrics

#### Custom Metrics
Consider adding:
- Campaign success/failure rates
- Email delivery statistics
- Employee database size

### Security Considerations

#### AWS Security
- Use IAM roles with minimal permissions
- Store secrets in SSM Parameter Store
- Enable CloudTrail logging
- Use VPC for enhanced security

#### SendGrid Security
- Use API keys with restricted permissions
- Verify sender domains
- Monitor for spam complaints

#### Application Security
- Input validation
- Rate limiting (consider adding)
- Authentication (consider adding for production)
- HTTPS only