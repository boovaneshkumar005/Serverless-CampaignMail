# Campaign Mailer

A serverless internal employee email campaign system built with **Go + AWS Lambda + MongoDB + SendGrid**.

Supports three local testing modes — no AWS account required for development.

## Features

- **Serverless Architecture**: AWS Lambda + API Gateway
- **Multi-Environment Support**: Local, Dev, and Production
- **Three Testing Modes**: Plain Go, SAM Local, Full LocalStack
- **Email Validation**: Automatic filtering of invalid email addresses
- **Campaign Logging**: Complete audit trail of sent campaigns
- **Input Validation**: Comprehensive request validation with detailed error messages
- **Health Checks**: Database connectivity monitoring
- **Department Filtering**: Target specific employee groups
- **Sandbox Mode**: Safe local testing without sending real emails
- **SendGrid Integration**: Professional email delivery service

## Documentation

- **[DEPLOYMENT.md](DEPLOYMENT.md)**: Complete deployment guide for all environments
- **[API_RESPONSES.md](API_RESPONSES.md)**: Detailed API response documentation including all error cases

---

## Architecture

**Queue-Based Fan-Out Architecture** for scalable email campaigns:

```
POST /campaign
      │
      ▼
API Gateway
      │
      ▼
Lambda 1 (Orchestrator)
├── Fetch template from MongoDB
├── Fetch employees by department
└── Queue individual email jobs to SQS
      │
      ▼
SQS Queue (email-jobs)
      │
      ▼
Lambda 2 (Worker) ──── MongoDB (templates collection)
      │
      ▼
SendGrid API ──── Employee inboxes
```

**Why Queue-Based?**
- **Scalability**: Send 1000s of emails without Lambda timeouts
- **Reliability**: Failed emails don't affect the entire campaign
- **Monitoring**: Track individual email delivery status
- **Cost-Effective**: Worker Lambdas scale independently

**Database Collections:**
- `employees`: Employee contact information
- `email_templates`: Reusable email templates
- `campaign_logs`: Campaign audit trail

---

## Prerequisites

| Tool | Purpose | Install |
|------|---------|---------|
| Go 1.21+ | Build the binary | https://go.dev |
| Docker Desktop | MongoDB + LocalStack | https://docker.com |
| AWS SAM CLI | SAM local testing | `brew install aws-sam-cli` |
| LocalStack CLI | Full AWS locally | `pip install localstack` |
| awscli-local | Talk to LocalStack | `pip install awscli-local` |

---

## SAM (Serverless Application Model) Guide

SAM provides the most accurate local testing experience by running your code in the official AWS Lambda runtime environment.

### Prerequisites

- AWS SAM CLI installed: `brew install aws-sam-cli` (or download from https://aws.amazon.com/serverless/sam/)
- Docker Desktop running
- MongoDB running: Either local Docker MongoDB (`make docker-up`) or AWS DocumentDB cluster
- Set AWS environment variables for SAM local testing

### Setting AWS Environment Variables

Before running SAM local commands, set these environment variables to simulate AWS services:

```bash
# Set AWS DocumentDB endpoint
export AWS_DOCUMENTDB_ENDPOINT="mongodb://your-docdb-cluster.cluster-xxxxxx.ap-south-1.docdb.amazonaws.com:27017"

# Set SendGrid API key
export AWS_SENDGRID_API_KEY="SG.your_sendgrid_api_key_here"
```

Or create a `.env.sam` file and load it:
```bash
# Create .env.sam file
echo "AWS_DOCUMENTDB_ENDPOINT=mongodb://your-docdb-cluster.cluster-xxxxxx.ap-south-1.docdb.amazonaws.com:27017" > .env.sam
echo "AWS_SENDGRID_API_KEY=SG.your_sendgrid_api_key_here" >> .env.sam

# Load environment variables
export $(cat .env.sam | xargs)
```

### SAM Local Commands

#### 1. Set AWS Environment Variables
```bash
# Required: Set these before running SAM commands
export AWS_DOCUMENTDB_ENDPOINT="mongodb://your-docdb-cluster.cluster-xxxxxx.ap-south-1.docdb.amazonaws.com:27017"
export AWS_SENDGRID_API_KEY="SG.your_sendgrid_api_key_here"

# Or use placeholder values for testing:
export AWS_DOCUMENTDB_ENDPOINT="mongodb://docdb-cluster-random123.ap-south-1.docdb.amazonaws.com:27017"
export AWS_SENDGRID_API_KEY="SG.placeholder_key_for_testing"

# Generate random AWS-like DocumentDB endpoint:
# echo "mongodb://docdb-cluster-$(openssl rand -hex 4).ap-south-1.docdb.amazonaws.com:27017"
```

#### 2. Build the Lambda binaries
```bash
make build
```
This creates Linux binaries compatible with AWS Lambda runtime.

#### 3. Start SAM Local API
```bash
sam local start-api --env-vars env.json --port 3000
```
- Starts API Gateway emulator on `http://localhost:3000`
- Uses `env.json` with environment variable substitution
- Automatically rebuilds Lambda containers when code changes

#### 3. Test the API
```bash
# Send a campaign
curl -X POST http://localhost:3000/campaign \
  -H "Content-Type: application/json" \
  -d '{
    "template_name": "merry_christmas",
    "department": "Engineering"
  }'

# Health check
curl http://localhost:3000/health
```

#### 4. Invoke Lambda directly (for debugging)
```bash
sam local invoke CampaignFunction \
  --env-vars env.json \
  --event events/post-campaign.json
```
- Bypasses API Gateway
- Uses the test event file
- Shows detailed logs and execution time

#### 5. Debug with logs
```bash
# Run with verbose logging
sam local start-api --env-vars env.json --port 3000 --debug
```

#### 6. Test with different environments
```bash
# Dev environment
sam local start-api --env-vars env.json --parameter-overrides Environment=dev

# Prod environment (uses SSM parameter resolution)
sam local start-api --parameter-overrides Environment=prod
```

### SAM Deployment to AWS

#### Deploy to Development
```bash
make deploy-dev
```

#### Deploy to Production
```bash
make deploy-prod
```

#### Manual SAM deployment
```bash
# Build first
make build

# Deploy with SAM
sam deploy \
  --stack-name campaign-mailer-dev \
  --parameter-overrides Environment=dev \
  --capabilities CAPABILITY_IAM \
  --region ap-south-1
```

### SAM Template Features

The `template.yaml` includes:
- **Two Lambda functions**: Orchestrator and Worker
- **API Gateway**: REST API with CORS enabled
- **SQS Queue**: For email job queuing
- **IAM Policies**: Minimal required permissions
- **Environment-specific configs**: Local/Dev/Prod parameters

### Troubleshooting SAM

#### Common Issues

**"docker: command not found"**
- Ensure Docker Desktop is running
- SAM requires Docker for Lambda emulation

**"Port 3000 already in use"**
```bash
# Kill process using port 3000
lsof -ti:3000 | xargs kill -9
```

**"MongoDB connection failed"**
```bash
# For local Docker MongoDB
make docker-up

# Check MongoDB logs
docker logs campaign_mongo

# For AWS DocumentDB, ensure:
# 1. DocumentDB cluster is running
# 2. Security group allows connections from your IP
# 3. SSL is properly configured
# 4. Update env.json with correct endpoint
```

**"SSM parameter not found"**
- For local testing, parameters are read from `env.json`
- For AWS deployment, create SSM parameters first (see DEPLOYMENT.md)
- Ensure AWS environment variables are set: `AWS_DOCUMENTDB_ENDPOINT` and `AWS_SENDGRID_API_KEY`

#### Useful SAM Commands

```bash
# Validate template
sam validate

# List all resources that will be created
sam build && sam deploy --guided

# Delete stack
sam delete --stack-name campaign-mailer-dev

# View stack outputs
sam list --stack-name campaign-mailer-dev

# Get API endpoint
sam list --stack-name campaign-mailer-dev --output json | jq -r '.[] | select(.OutputKey=="ApiUrl") | .OutputValue'
```

---

## Quick Start

### Option 1 — Plain Go server (fastest)

No Docker, no AWS, just Go.

```bash
# 1. Start MongoDB
make docker-up

# 2. Copy env and fill in values
cp .env.example .env.local

# 3. Start local server
make local

# 4. Send a test request
curl -X POST http://localhost:8080/campaign \
  -H "Content-Type: application/json" \
  -d '{
    "template_name": "merry_christmas",
    "department": "Engineering"
  }'
```

### Option 2 — SAM Local (real Lambda runtime)

Runs your binary inside the official `amazon/lambda-go` Docker image.

```bash
make sam-local       # starts API on localhost:3000
make sam-invoke      # single invoke using events/post-campaign.json
```

### Option 3 — LocalStack (full AWS locally)

Full AWS — Lambda + API Gateway + SSM + S3 + CloudWatch logs, all on your laptop.

```bash
make stack-up        # starts LocalStack + MongoDB, builds + deploys Lambda
make test-send       # fires a real POST through API Gateway → Lambda
make logs            # tail CloudWatch-style logs
make redeploy        # after code changes, rebuild and redeploy
make stack-down      # stop everything
```

---

## API

### POST /campaign

Send a campaign to employees using a predefined email template.

**Request body:**

```json
{
  "template_name": "merry_christmas",
  "department":   "Engineering"
}
```

- `template_name`: Name of the email template (stored in MongoDB)
- `department`: Optional — filter to specific department, omit to send to **all active employees**

**Available Templates:**
- `merry_christmas`: Holiday greeting
- `team_lunch`: Team lunch invitation  
- `welcome_new_employee`: Welcome message

**Response:**

```json
{
  "success":    true,
  "total_sent": 2,
  "message":    "Campaign queued successfully"
}
```

---

## Project Structure

```
campaign-mailer/
├── cmd/
│   ├── campaign/
│   │   ├── main.go              # Orchestrator handler (queues email jobs)
│   │   └── lambda/main.go       # Lambda entrypoint (thin wrapper)
│   ├── worker/
│   │   ├── main.go              # Worker handler (processes SQS messages)
│   │   └── lambda/main.go       # Worker Lambda entrypoint
│   └── local/main.go            # Local HTTP server wrapper
├── internal/
│   ├── aws/config.go            # LocalStack vs real AWS switcher
│   ├── db/mongo.go              # MongoDB singleton connection
│   ├── mailer/sendgrid.go       # SendGrid integration + sandbox mode
│   └── models/models.go         # Employee, EmailTemplate, EmailJob structs
├── scripts/
│   ├── localstack-init.sh       # Auto-creates AWS resources in LocalStack
│   └── seed.js                  # Seeds MongoDB with sample employees + templates
├── events/
│   └── post-campaign.json       # Mock event for sam invoke
├── templates/
│   └── campaign.html            # Email HTML template
├── .github/
│   └── workflows/deploy.yml     # GitHub Actions CI/CD
├── DEPLOYMENT.md                # Comprehensive deployment guide
├── API_RESPONSES.md             # Complete API response documentation
├── template.yaml                # SAM / CloudFormation definition
├── docker-compose.yml           # LocalStack + MongoDB
├── env.json                     # SAM local env vars (gitignored)
├── .env.example                 # Safe template to commit
├── .gitignore
├── Makefile
└── go.mod
```

---

## Environment Variables

| Variable | Description | Local value |
|----------|-------------|-------------|
| `MONGO_URI` | MongoDB connection string | `mongodb://localhost:27017` |
| `MONGO_DB` | Database name | `company` |
| `SENDGRID_API_KEY` | SendGrid API key | any fake value |
| `SENDGRID_FROM_EMAIL` | Verified sender email | `test@company.com` |
| `SENDGRID_SANDBOX` | Skip real email sends | `true` |
| `ENVIRONMENT` | `local` / `dev` / `prod` | `local` |

---

## Testing Modes Comparison

| Mode | Command | Lambda runtime | AWS services | Speed |
|------|---------|---------------|--------------|-------|
| Plain Go | `make local` | No | No | Instant |
| SAM Local | `make sam-local` | Real (Docker) | API GW only | ~5s startup |
| LocalStack | `make stack-up` | Real (Docker) | Full AWS | ~15s startup |

**Recommended workflow:**
- Day-to-day coding → `make local`
- Before pushing PR → `make sam-local` or `make stack-up`
- Production deploy → GitHub Actions (auto on merge to main)

---

## Deployment

Secrets are stored in **AWS SSM Parameter Store**, never in code or environment files.

```bash
# Set secrets in SSM before deploying
aws ssm put-parameter --name /campaign/prod/mongo_uri    --value "mongodb+srv://..." --type SecureString
aws ssm put-parameter --name /campaign/prod/sendgrid_key --value "SG.xxx"            --type SecureString

# Deploy to dev
make deploy-dev

# Deploy to prod (requires confirmation prompt)
make deploy-prod
```

GitHub Actions deploys automatically:
- Push to `main` → deploys to **dev**
- Manual trigger → deploys to **prod** (requires approval)

Add these secrets to your GitHub repo (Settings → Secrets):
- `AWS_ACCESS_KEY_ID`
- `AWS_SECRET_ACCESS_KEY`

---

## Sample Employees (seeded automatically)

| Name | Department | Active |
|------|-----------|--------|
| Arjun Kumar | Engineering | Yes |
| Priya Sharma | Engineering | Yes |
| Ravi Nair | HR | Yes |
| Sneha Patel | Marketing | Yes |
| Kiran Reddy | Engineering | No (won't receive campaigns) |
| Meera Iyer | Finance | Yes |
| Vikram Singh | Marketing | Yes |
