package worker

import (
	"context"
	"encoding/json"
	"log"

	"github.com/aws/aws-lambda-go/events"
	"go.mongodb.org/mongo-driver/bson"

	"campaign-mailer/internal/db"
	"campaign-mailer/internal/mailer"
	"campaign-mailer/internal/models"
)

func init() {
	// Runs once on cold start — establishes the MongoDB singleton connection.
	db.Init()
}

// Handler processes SQS messages containing email jobs
func Handler(ctx context.Context, sqsEvent events.SQSEvent) error {
	for _, message := range sqsEvent.Records {
		if err := processEmailJob(ctx, message.Body); err != nil {
			log.Printf("Failed to process email job: %v", err)
			// In production, you might want to send failed messages to a dead letter queue
			return err
		}
	}

	return nil
}

// processEmailJob processes a single email job from SQS
func processEmailJob(ctx context.Context, messageBody string) error {
	// Parse the email job
	var job models.EmailJob
	if err := json.Unmarshal([]byte(messageBody), &job); err != nil {
		return err
	}

	log.Printf("Processing email job: template=%s, employee=%s (%s)",
		job.TemplateName, job.EmployeeName, job.EmployeeEmail)

	// Fetch the email template
	template, err := fetchTemplate(ctx, job.TemplateName)
	if err != nil {
		log.Printf("Failed to fetch template %s: %v", job.TemplateName, err)
		return err
	}

	// Create a campaign request from the template
	campaignReq := models.CampaignRequest{
		Subject:    template.Subject,
		Title:      template.Title,
		Body:       template.Body,
		HTMLBody:   template.HTMLBody,
		SenderName: template.SenderName,
	}

	// Create employee object
	employee := models.Employee{
		ID:    job.EmployeeID,
		Name:  job.EmployeeName,
		Email: job.EmployeeEmail,
	}

	// Send the email
	sent, err := mailer.SendIndividualEmail(campaignReq, employee)
	if err != nil {
		log.Printf("Failed to send email to %s: %v", employee.Email, err)
		// Update campaign log with individual failure
		updateCampaignLog(ctx, job.CampaignID, employee.ID, "failed", err.Error())
		return err
	}

	if sent > 0 {
		log.Printf("Email sent successfully to %s", employee.Email)
		// Update campaign log with individual success
		updateCampaignLog(ctx, job.CampaignID, employee.ID, "sent", "")
	}

	return nil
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

// updateCampaignLog updates the status of individual email sends in the campaign log
func updateCampaignLog(ctx context.Context, campaignID, employeeID, status, errorMsg string) {
	col := db.GetCollection("campaign_logs")

	// This is a simplified approach. In production, you might want a separate collection
	// for individual email statuses or use a more sophisticated logging mechanism
	log.Printf("Campaign %s - Employee %s: %s (%s)", campaignID, employeeID, status, errorMsg)
}