# Campaign Mailer - API Responses

This document details all possible responses from the Campaign Mailer API endpoints, including success and failure cases.

## Table of Contents
- [POST /campaign](#post-campaign)
- [GET /health](#get-health)
- [Error Response Format](#error-response-format)
- [HTTP Status Codes](#http-status-codes)

## POST /campaign

Queues an email campaign to employees using a predefined email template. Uses a queue-based fan-out architecture for scalability.

### Request
```http
POST /campaign
Content-Type: application/json

{
  "template_name": "merry_christmas",
  "department": "Engineering"
}
```

### Success Responses

#### 200 OK - Campaign Queued Successfully
```json
{
  "success": true,
  "total_sent": 5,
  "message": "Campaign queued successfully"
}
```

**Description**: Campaign jobs have been queued to SQS for processing by worker Lambda functions.

**Conditions**:
- Valid request body
- Template exists in database
- Active employees found (with optional department filter)
- SQS queue is accessible
- No system errors

#### 200 OK - No Recipients Found
```json
{
  "success": true,
  "total_sent": 0,
  "message": "No active employees found for the given filter"
}
```

**Description**: No active employees match the specified criteria.

**Conditions**:
- Valid request body
- Template exists
- No active employees in database or matching department filter

### Error Responses

#### 400 Bad Request - Invalid Request Body
```json
{
  "message": "invalid request body",
  "error": "invalid character '}' looking for beginning of value"
}
```

**Description**: The request body is not valid JSON or missing required fields.

**Conditions**:
- Malformed JSON
- Missing required fields (`template_name`)
- Invalid field types

**Common Causes**:
- Missing quotes around string values
- Invalid JSON syntax
- Extra commas
- Wrong field names

#### 400 Bad Request - Missing Required Fields
```json
{
  "message": "validation failed",
  "error": "template_name is required and cannot be empty"
}
```

**Description**: Required fields are missing, empty, or invalid.

**Conditions**:
- `template_name` is empty or missing
- `template_name` exceeds 50 characters
- `department` exceeds 50 characters (if provided)

#### 400 Bad Request - Template Not Found
```json
{
  "message": "template not found",
  "error": "mongo: no documents in result"
}
```

**Description**: The specified email template does not exist in the database.

**Conditions**:
- Valid request body
- `template_name` does not match any template in the `email_templates` collection

**Troubleshooting**:
- Check available templates in MongoDB
- Verify template name spelling
- Ensure templates are seeded in database

#### 400 Bad Request - Invalid Department
```json
{
  "message": "invalid department name"
}
```

**Description**: The department name contains invalid characters or is too long.

**Conditions**:
- `department` field contains characters outside: `a-zA-Z0-9 -`
- `department` field is longer than 50 characters

#### 500 Internal Server Error - Database Connection Failed
```json
{
  "message": "failed to fetch employees",
  "error": "database connection error"
}
```

**Description**: Unable to connect to or query the MongoDB database.

**Conditions**:
- MongoDB server unreachable
- Authentication failure
- Database permissions issue
- Network connectivity problems

**Troubleshooting**:
- Check `MONGO_URI` environment variable
- Verify MongoDB server is running
- Check database credentials
- Review MongoDB logs

#### 500 Internal Server Error - Template Fetch Failed
```json
{
  "message": "template not found",
  "error": "connection refused"
}
```

**Description**: Unable to fetch the email template from MongoDB.

**Conditions**:
- MongoDB server unreachable during template fetch
- Database permissions issue
- Network connectivity problems

**Troubleshooting**:
- Check `MONGO_URI` environment variable
- Verify MongoDB server is running
- Check database credentials
- Ensure `email_templates` collection exists

#### 500 Internal Server Error - SQS Queue Failed
```json
{
  "message": "failed to queue email jobs",
  "error": "Unable to send message to SQS"
}
```

**Description**: Unable to send email jobs to the SQS queue.

**Conditions**:
- SQS service unavailable
- Invalid queue URL or permissions
- Network connectivity problems
- AWS credentials issue (in production)

**Troubleshooting**:
- Check AWS credentials (in production)
- Verify SQS queue exists
- Check CloudWatch logs for detailed error
- Ensure Lambda has SQS permissions

**Conditions**:
- Invalid API key (401)
- Insufficient permissions (403)
- Rate limit exceeded (429)
- Invalid request format (400)
- SendGrid service issues (5xx)

**Common SendGrid Error Codes**:
- `401 Unauthorized`: Invalid API key
- `403 Forbidden`: Insufficient permissions
- `429 Too Many Requests`: Rate limit exceeded
- `400 Bad Request`: Invalid request parameters

#### 500 Internal Server Error - MongoDB Query Failed
```json
{
  "message": "failed to fetch employees"
}
```

**Description**: Database query execution failed.

**Conditions**:
- Invalid query syntax
- Collection doesn't exist
- Index issues
- Cursor timeout

## GET /health

Health check endpoint.

### Request
```http
GET /health
```

### Success Response

#### 200 OK - Service Healthy
```json
{
  "status": "ok"
}
```

**Description**: Service is running and basic checks passed.

**Conditions**:
- Application is running
- HTTP server responding

### Error Responses

#### 500 Internal Server Error - Service Unhealthy
```json
{
  "status": "error",
  "message": "database connection failed"
}
```

**Description**: Service has issues (database, external services, etc.).

**Conditions**:
- MongoDB connection failed
- Critical service dependencies down

## Error Response Format

All error responses follow a consistent format:

```json
{
  "message": "human-readable error description"
}
```

**Fields**:
- `message` (string): Descriptive error message for debugging and user feedback

## HTTP Status Codes

| Code | Meaning | Usage |
|------|---------|-------|
| 200 | OK | Successful campaign send or health check |
| 400 | Bad Request | Invalid request data or missing required fields |
| 500 | Internal Server Error | Server-side errors (database, external services) |

## Response Headers

All responses include:
```
Content-Type: application/json
```

API Gateway responses also include:
```
Access-Control-Allow-Origin: *
Access-Control-Allow-Headers: Content-Type
Access-Control-Allow-Methods: GET,POST,OPTIONS
```

## Rate Limiting

Currently, there is no rate limiting implemented. Consider adding:
- Per-IP rate limiting
- Per-user rate limiting (if authentication is added)
- Burst rate limiting for campaigns

## Timeout Behavior

- Lambda timeout: 30 seconds
- Database query timeout: 10 seconds (connection)
- SendGrid API timeout: Default HTTP client timeout

## Logging

All requests and errors are logged with:
- Request ID (if provided by API Gateway)
- Timestamp
- Error details
- Campaign metadata (in production)

## Validation Rules

### CampaignRequest Validation
- `subject`: Required, non-empty string, max 78 characters (email subject limit)
- `body`: Required, non-empty string
- `html_body`: Optional, valid HTML string
- `sender_name`: Optional, non-empty string
- `department`: Optional, must match existing department names
- `title`: Optional, non-empty string

### Employee Data Validation
- `email`: Must be valid email format
- `active`: Boolean, only active employees receive emails
- `department`: Optional, used for filtering

## Error Scenarios Testing

### Local Testing
```bash
# Invalid JSON
curl -X POST http://localhost:8080/campaign \
  -H "Content-Type: application/json" \
  -d '{"subject": "test", invalid}'

# Missing required fields
curl -X POST http://localhost:8080/campaign \
  -H "Content-Type: application/json" \
  -d '{"sender_name": "HR"}'

# Database connection failure (stop MongoDB)
make docker-down
curl -X POST http://localhost:8080/campaign \
  -H "Content-Type: application/json" \
  -d '{"subject": "test", "body": "test"}'
```

### Production Monitoring
Monitor for:
- 5xx errors in CloudWatch
- SendGrid delivery failures
- Database connection issues
- Lambda timeouts

## Future Enhancements

Consider adding:
- Detailed error codes
- Request ID in responses
- Pagination for large responses
- Structured error responses with error codes
- Retry mechanisms for transient failures
- Circuit breakers for external service failures