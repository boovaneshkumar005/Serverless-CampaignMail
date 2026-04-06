#!/bin/bash
# LocalStack initialization script
# Runs automatically when LocalStack container starts (ready.d hook)
# Creates all AWS resources needed for the campaign-mailer application

set -e

echo ""
echo "======================================"
echo "  LocalStack init starting..."
echo "======================================"

export AWS_ACCESS_KEY_ID=test
export AWS_SECRET_ACCESS_KEY=test
export AWS_DEFAULT_REGION=ap-south-1
LOCALSTACK_URL="http://localhost:4566"

# ── SSM Parameters (secrets store) ───────────────────────────────────────────
echo "[1/5] Creating SSM parameters..."

aws --endpoint-url=$LOCALSTACK_URL ssm put-parameter \
  --name "/campaign/local/mongo_uri" \
  --value "mongodb://mongo:27017" \
  --type SecureString \
  --overwrite \
  --region ap-south-1

aws --endpoint-url=$LOCALSTACK_URL ssm put-parameter \
  --name "/campaign/local/sendgrid_key" \
  --value "SG.fake_localstack_key" \
  --type SecureString \
  --overwrite \
  --region ap-south-1

echo "  SSM parameters created."

# ── S3 bucket for Lambda deployment artifacts ─────────────────────────────────
echo "[2/5] Creating S3 deployment bucket..."

aws --endpoint-url=$LOCALSTACK_URL s3 mb s3://campaign-mailer-deployments \
  --region ap-south-1 2>/dev/null || echo "  Bucket already exists."

echo "  S3 bucket ready."

# ── Build Go Lambda binary ────────────────────────────────────────────────────
echo "[3/5] Building Go Lambda binary..."

cd /var/task 2>/dev/null || cd /tmp

# Check if pre-built bootstrap exists (mounted from host via Makefile)
if [ -f "/var/task/bootstrap" ]; then
  echo "  Using pre-built bootstrap binary."
  cp /var/task/bootstrap /tmp/bootstrap
else
  echo "  No pre-built binary found. Please run 'make build' before 'make stack-up'."
  echo "  Creating a placeholder for now..."
  echo '#!/bin/bash' > /tmp/bootstrap
  chmod +x /tmp/bootstrap
fi

cd /tmp
zip -q campaign.zip bootstrap

aws --endpoint-url=$LOCALSTACK_URL s3 cp campaign.zip \
  s3://campaign-mailer-deployments/campaign.zip \
  --region ap-south-1

echo "  Binary uploaded to S3."

# ── Create Lambda function ────────────────────────────────────────────────────
echo "[4/5] Creating Lambda function..."

aws --endpoint-url=$LOCALSTACK_URL lambda create-function \
  --function-name campaign-mailer \
  --runtime provided.al2 \
  --handler bootstrap \
  --role arn:aws:iam::000000000000:role/lambda-role \
  --code S3Bucket=campaign-mailer-deployments,S3Key=campaign.zip \
  --environment "Variables={
    MONGO_URI=mongodb://mongo:27017,
    MONGO_DB=company,
    SENDGRID_API_KEY=SG.fake_localstack_key,
    SENDGRID_FROM_EMAIL=test@company.com,
    SENDGRID_SANDBOX=true,
    ENVIRONMENT=local
  }" \
  --timeout 30 \
  --memory-size 128 \
  --region ap-south-1 2>/dev/null || \
aws --endpoint-url=$LOCALSTACK_URL lambda update-function-configuration \
  --function-name campaign-mailer \
  --environment "Variables={
    MONGO_URI=mongodb://mongo:27017,
    MONGO_DB=company,
    SENDGRID_API_KEY=SG.fake_localstack_key,
    SENDGRID_FROM_EMAIL=test@company.com,
    SENDGRID_SANDBOX=true,
    ENVIRONMENT=local
  }" \
  --region ap-south-1

echo "  Lambda function ready."

# ── Create API Gateway and wire to Lambda ─────────────────────────────────────
echo "[5/5] Creating API Gateway..."

API_ID=$(aws --endpoint-url=$LOCALSTACK_URL apigateway create-rest-api \
  --name campaign-mailer-api \
  --region ap-south-1 \
  --query 'id' --output text)

ROOT_ID=$(aws --endpoint-url=$LOCALSTACK_URL apigateway get-resources \
  --rest-api-id $API_ID \
  --region ap-south-1 \
  --query 'items[0].id' --output text)

RESOURCE_ID=$(aws --endpoint-url=$LOCALSTACK_URL apigateway create-resource \
  --rest-api-id $API_ID \
  --parent-id $ROOT_ID \
  --path-part campaign \
  --region ap-south-1 \
  --query 'id' --output text)

aws --endpoint-url=$LOCALSTACK_URL apigateway put-method \
  --rest-api-id $API_ID \
  --resource-id $RESOURCE_ID \
  --http-method POST \
  --authorization-type NONE \
  --region ap-south-1

aws --endpoint-url=$LOCALSTACK_URL apigateway put-integration \
  --rest-api-id $API_ID \
  --resource-id $RESOURCE_ID \
  --http-method POST \
  --type AWS_PROXY \
  --integration-http-method POST \
  --uri "arn:aws:apigateway:ap-south-1:lambda:path/2015-03-31/functions/arn:aws:lambda:ap-south-1:000000000000:function:campaign-mailer/invocations" \
  --region ap-south-1

aws --endpoint-url=$LOCALSTACK_URL apigateway create-deployment \
  --rest-api-id $API_ID \
  --stage-name local \
  --region ap-south-1

echo "  API Gateway ready."
echo ""
echo "======================================"
echo "  LocalStack setup complete!"
echo ""
echo "  API endpoint:"
echo "  POST http://localhost:4566/restapis/$API_ID/local/_user_request_/campaign"
echo ""
echo "  Or use: make test-send"
echo "======================================"
echo ""
