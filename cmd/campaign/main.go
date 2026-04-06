package campaign

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/sqs"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"campaign-mailer/internal/db"
	"campaign-mailer/internal/models"
)

func init() {
	// Runs once on cold start — establishes the MongoDB singleton connection.
	// On warm invocations this is a no-op (sync.Once inside db.Init).
	db.Init()
}

// Handler is the Lambda entry point. Exported so it can be called by:
//   - cmd/campaign/lambda/main.go  → real AWS Lambda runtime
//   - cmd/local/main.go            → local plain HTTP server
func Handler(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	// 1. Parse request body
	var campaignReq models.CampaignRequest
	if err := json.Unmarshal([]byte(req.Body), &campaignReq); err != nil {
		return jsonResponse(http.StatusBadRequest, map[string]string{
			"message": "invalid request body",
			"error":   err.Error(),
		}), nil
	}

	// 2. Validate request
	if err := campaignReq.Validate(); err != nil {
		return jsonResponse(http.StatusBadRequest, map[string]string{
			"message": "validation failed",
			"error":   err.Error(),
		}), nil
	}

	// 3. Validate department if provided
	if campaignReq.Department != "" && !models.IsValidDepartment(campaignReq.Department) {
		return jsonResponse(http.StatusBadRequest, map[string]string{
			"message": "invalid department name",
		}), nil
	}

	// 4. Fetch email template from MongoDB
	template, err := fetchTemplate(ctx, campaignReq.TemplateName)
	if err != nil {
		log.Printf("fetchTemplate error: %v", err)
		return jsonResponse(http.StatusBadRequest, map[string]string{
			"message": "template not found",
			"error":   err.Error(),
		}), nil
	}

	// 5. Fetch active employees from MongoDB (optionally filtered by department)
	employees, err := fetchEmployees(ctx, campaignReq.Department)
	if err != nil {
		log.Printf("fetchEmployees error: %v", err)
		return jsonResponse(http.StatusInternalServerError, map[string]string{
			"message": "failed to fetch employees",
			"error":   "database connection error",
		}), nil
	}

	if len(employees) == 0 {
		// Log the failed attempt
		logCampaign(ctx, campaignReq.TemplateName, campaignReq.Department, employees, "no_recipients", "No active employees found for the given filter")
		return jsonResponse(http.StatusOK, models.CampaignResult{
			Success:   true,
			TotalSent: 0,
			Message:   "No active employees found for the given filter",
		}), nil
	}

	// 6. Create campaign log entry
	campaignID := primitive.NewObjectID().Hex()
	logCampaign(ctx, campaignReq.TemplateName, campaignReq.Department, employees, campaignID, "queued", "")

	// 7. Queue email jobs to SQS
	queued, err := queueEmailJobs(ctx, campaignReq.TemplateName, employees, campaignID)
	if err != nil {
		log.Printf("queueEmailJobs error: %v", err)
		// Update campaign log with failure
		updateCampaignStatus(ctx, campaignID, "failed", err.Error())
		return jsonResponse(http.StatusInternalServerError, map[string]string{
			"message": "failed to queue email jobs",
			"error":   err.Error(),
		}), nil
	}

	// 8. Return success result
	return jsonResponse(http.StatusOK, models.CampaignResult{
		Success:   true,
		TotalSent: queued,
		Message:   "Campaign queued successfully",
	}), nil
}

// fetchTemplate retrieves an email template from MongoDB by name
func fetchTemplate(ctx context.Context, templateName string) (*models.EmailTemplate, error) {
	col := db.GetCollection("email_templates")

	var template models.EmailTemplate
	err := col.FindOne(ctx, bson.M{"name": templateName}).Decode(&template)
	if err != nil {
		return nil, err
	}

	return &template, nil
}

// queueEmailJobs sends individual email jobs to SQS for processing by the worker Lambda
func queueEmailJobs(ctx context.Context, templateName string, employees []models.Employee, campaignID string) (int, error) {
	// Create AWS session
	sess, err := session.NewSession(&aws.Config{
		Region: aws.String("ap-south-1"), // or get from env
	})
	if err != nil {
		return 0, err
	}

	sqsSvc := sqs.New(sess)

	// Get queue URL - in local development this will be different
	queueName := "email-jobs"
	if os.Getenv("ENVIRONMENT") == "local" {
		// For local SAM development, use the LocalStack SQS endpoint
		queueName = "email-jobs"
		// The queue URL will be resolved by AWS SDK when using LocalStack
	}

	// Get queue URL
	queueURLInput := &sqs.GetQueueUrlInput{
		QueueName: aws.String(queueName),
	}
	queueURLResult, err := sqsSvc.GetQueueUrl(queueURLInput)
	if err != nil {
		return 0, err
	}
	queueURL := *queueURLResult.QueueUrl

	queued := 0
	for _, emp := range employees {
		job := models.EmailJob{
			TemplateName:  templateName,
			EmployeeID:    emp.ID,
			EmployeeName:  emp.Name,
			EmployeeEmail: emp.Email,
			CampaignID:    campaignID,
		}

		jobJSON, err := json.Marshal(job)
		if err != nil {
			log.Printf("Failed to marshal job for employee %s: %v", emp.Email, err)
			continue
		}

		_, err = sqsSvc.SendMessage(&sqs.SendMessageInput{
			QueueUrl:    aws.String(queueURL),
			MessageBody: aws.String(string(jobJSON)),
		})
		if err != nil {
			log.Printf("Failed to queue job for employee %s: %v", emp.Email, err)
			continue
		}

		queued++
	}

	return queued, nil
}

// logCampaign saves campaign details to MongoDB for auditing
func logCampaign(ctx context.Context, templateName, department string, employees []models.Employee, campaignID, status, errorMsg string) {
	col := db.GetCollection("campaign_logs")

	recipientIDs := make([]string, len(employees))
	for i, emp := range employees {
		recipientIDs[i] = emp.ID
	}

	logEntry := models.CampaignLog{
		ID:           campaignID,
		TemplateName: templateName,
		Department:   department,
		TotalSent:    len(employees),
		RecipientIDs: recipientIDs,
		SentAt:       time.Now(),
		Status:       status,
		ErrorMessage: errorMsg,
	}

	_, err := col.InsertOne(ctx, logEntry)
	if err != nil {
		log.Printf("Failed to log campaign: %v", err)
	}
}

// updateCampaignStatus updates the status of an existing campaign log
func updateCampaignStatus(ctx context.Context, campaignID, status, errorMsg string) {
	col := db.GetCollection("campaign_logs")

	update := bson.M{
		"$set": bson.M{
			"status": status,
			"error_message": errorMsg,
		},
	}

	_, err := col.UpdateOne(ctx, bson.M{"_id": campaignID}, update)
	if err != nil {
		log.Printf("Failed to update campaign status: %v", err)
	}
}

// jsonResponse builds an APIGatewayProxyResponse with JSON body.
func jsonResponse(statusCode int, body interface{}) events.APIGatewayProxyResponse {
	b, _ := json.Marshal(body)
	return events.APIGatewayProxyResponse{
		StatusCode: statusCode,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       string(b),
	}
}
