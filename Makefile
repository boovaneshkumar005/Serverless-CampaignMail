BINARY=bootstrap
REGION=ap-south-1

# ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
#  HELP
# ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
.PHONY: help
help:
	@echo ""
	@echo "  Campaign Mailer — Available Commands"
	@echo "  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
	@echo ""
	@echo "  LOCAL DEVELOPMENT (no AWS needed)"
	@echo "  make local          Start plain Go HTTP server on :8080"
	@echo "  make docker-up      Start only MongoDB in Docker"
	@echo "  make docker-down    Stop MongoDB"
	@echo ""
	@echo "  SAM LOCAL (emulates Lambda + API Gateway)"
	@echo "  make sam-local      Build + start SAM local API on :3000"
	@echo "  make sam-invoke     Invoke Lambda once with events/post-campaign.json"
	@echo ""
	@echo "  LOCALSTACK (full AWS on your laptop)"
	@echo "  make stack-up       Start LocalStack + MongoDB + deploy Lambdas"
	@echo "  make stack-down     Stop and remove all containers"
	@echo "  make redeploy       Rebuild binaries and redeploy to LocalStack"
	@echo "  make test-send      Send a test campaign to LocalStack"
	@echo "  make logs           Tail Lambda logs from LocalStack"
	@echo "  make ssm-list       List all SSM parameters in LocalStack"
	@echo "  make api-url        Print the LocalStack API Gateway URL"
	@echo ""
	@echo "  BUILD & DEPLOY"
	@echo "  make build          Build Linux Lambda binary"
	@echo "  make test           Run unit tests"
	@echo "  make deploy-dev     Deploy to AWS dev environment"
	@echo "  make deploy-prod    Deploy to AWS prod environment"
	@echo ""

# ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
#  LOCAL — plain Go HTTP server (fastest, no Docker needed)
# ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
.PHONY: local
local:
	@echo "Starting local HTTP server on http://localhost:8080"
	@export $$(cat .env.local | grep -v '^#' | xargs) && \
		go run ./cmd/local/main.go

# ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
#  DOCKER — MongoDB only
# ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
.PHONY: docker-up docker-down
docker-up:
	docker-compose up -d mongo
	@echo "MongoDB running on localhost:27017"

docker-down:
	docker-compose down

# ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
#  SAM LOCAL — emulates real Lambda + API Gateway via Docker
# ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
.PHONY: sam-local sam-invoke
sam-local: build docker-up
	@echo "Starting SAM local API on http://localhost:3000"
	sam local start-api \
		--env-vars env.json \
		--docker-network campaign-net \
		--port 3000

sam-invoke: build docker-up
	@echo "Invoking Lambda with test event..."
	sam local invoke CampaignFunction \
		--env-vars env.json \
		--docker-network campaign-net \
		--event events/post-campaign.json

# ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
#  LOCALSTACK — full AWS environment on your laptop
# ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
.PHONY: stack-up stack-down redeploy test-send logs ssm-list api-url

stack-up: build
	@echo "Starting LocalStack + MongoDB..."
	docker-compose up -d
	@echo "Waiting for LocalStack to be ready..."
	@until curl -sf http://localhost:4566/_localstack/health | grep -q '"lambda"'; do \
		printf '.'; sleep 2; \
	done
	@echo ""
	@echo "LocalStack is up!"
	@echo "Run 'make api-url' to get your endpoint."

stack-down:
	docker-compose down -v
	@echo "All containers stopped and volumes removed."

redeploy: build
	@echo "Uploading new binary to LocalStack..."
	zip -q campaign.zip $(BINARY)
	awslocal s3 cp campaign.zip s3://campaign-mailer-deployments/campaign.zip \
		--region $(REGION)
	awslocal lambda update-function-code \
		--function-name campaign-mailer \
		--s3-bucket campaign-mailer-deployments \
		--s3-key campaign.zip \
		--region $(REGION)
	@echo "Lambda redeployed to LocalStack."

api-url:
	@API_ID=$$(awslocal apigateway get-rest-apis \
		--region $(REGION) \
		--query 'items[?name==`campaign-mailer-api`].id' \
		--output text); \
	echo ""; \
	echo "  POST http://localhost:4566/restapis/$$API_ID/local/_user_request_/campaign"; \
	echo ""

test-send:
	@API_ID=$$(awslocal apigateway get-rest-apis \
		--region $(REGION) \
		--query 'items[?name==`campaign-mailer-api`].id' \
		--output text); \
	echo "Sending test campaign to LocalStack..."; \
	curl -s -X POST \
		"http://localhost:4566/restapis/$$API_ID/local/_user_request_/campaign" \
		-H "Content-Type: application/json" \
		-d '{ \
			"template_name": "merry_christmas", \
			"department": "Engineering" \
		}' | python3 -m json.tool 2>/dev/null || echo "(install python3 for pretty output)"

logs:
	@echo "Tailing Lambda logs from LocalStack (Ctrl+C to stop)..."
	awslocal logs tail /aws/lambda/campaign-mailer \
		--follow \
		--region $(REGION)

ssm-list:
	@echo "SSM Parameters in LocalStack:"
	awslocal ssm get-parameters-by-path \
		--path "/campaign" \
		--recursive \
		--with-decryption \
		--region $(REGION) \
		--query 'Parameters[*].{Name:Name,Value:Value}' \
		--output table

# ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
#  BUILD & TEST
# ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
.PHONY: build test clean

build:
	@echo "Building Lambda binaries for Linux..."
	@echo "Building orchestrator..."
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 \
		go build -o $(BINARY) ./cmd/campaign/lambda/main.go
	@echo "Building worker..."
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 \
		go build -o cmd/worker/bootstrap ./cmd/worker/lambda/main.go
	@echo "Binaries built: $(BINARY), cmd/worker/bootstrap"

test:
	@echo "Running tests..."
	go test ./... -v

clean:
	rm -f $(BINARY) cmd/worker/bootstrap campaign.zip
	@echo "Cleaned build artifacts."

# ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
#  PRODUCTION DEPLOY (requires AWS credentials)
# ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
.PHONY: deploy-dev deploy-prod

deploy-dev: build
	@echo "Deploying to DEV environment..."
	sam deploy \
		--stack-name campaign-mailer-dev \
		--parameter-overrides Environment=dev \
		--capabilities CAPABILITY_IAM \
		--region $(REGION) \
		--no-confirm-changeset

deploy-prod: build
	@echo "Deploying to PROD environment..."
	@read -p "Are you sure you want to deploy to PRODUCTION? [y/N] " confirm && \
		[ "$$confirm" = "y" ] || exit 1
	sam deploy \
		--stack-name campaign-mailer-prod \
		--parameter-overrides Environment=prod \
		--capabilities CAPABILITY_IAM \
		--region $(REGION)
