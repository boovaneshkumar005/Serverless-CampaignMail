package models

import (
	"errors"
	"net/mail"
	"strings"
	"time"
)

// Employee represents a company employee stored in MongoDB
type Employee struct {
	ID         string `bson:"_id,omitempty" json:"id"`
	Name       string `bson:"name"          json:"name"`
	Email      string `bson:"email"         json:"email"`
	Department string `bson:"department"    json:"department"`
	Active     bool   `bson:"active"        json:"active"`
}

// EmailTemplate represents an email template stored in MongoDB
type EmailTemplate struct {
	ID          string `bson:"_id,omitempty" json:"id"`
	Name        string `bson:"name"          json:"name"`         // e.g., "merry_christmas"
	Subject     string `bson:"subject"       json:"subject"`
	Title       string `bson:"title"         json:"title"`
	Body        string `bson:"body"          json:"body"`         // plain text
	HTMLBody    string `bson:"html_body"     json:"html_body"`    // rich HTML
	SenderName  string `bson:"sender_name"   json:"sender_name"`
	CreatedAt   time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time `bson:"updated_at" json:"updated_at"`
}

// EmailJob represents a single email to be sent via SQS
type EmailJob struct {
	TemplateName string `json:"template_name"`
	EmployeeID   string `json:"employee_id"`
	EmployeeName string `json:"employee_name"`
	EmployeeEmail string `json:"employee_email"`
	CampaignID   string `json:"campaign_id"`
}

// CampaignRequest is the JSON payload sent to POST /campaign
type CampaignRequest struct {
	TemplateName string `json:"template_name"` // e.g., "merry_christmas"
	Department   string `json:"department"`    // empty = send to all active employees
}

// CampaignResult is returned in the API response
type CampaignResult struct {
	Success   bool   `json:"success"`
	TotalSent int    `json:"total_sent"`
	Message   string `json:"message"`
}

// CampaignLog tracks sent campaigns for auditing and analytics
type CampaignLog struct {
	ID           string    `bson:"_id,omitempty" json:"id"`
	TemplateName string    `bson:"template_name" json:"template_name"`
	Department   string    `bson:"department" json:"department"`
	TotalSent    int       `bson:"total_sent" json:"total_sent"`
	RecipientIDs []string  `bson:"recipient_ids" json:"recipient_ids"`
	SentAt       time.Time `bson:"sent_at" json:"sent_at"`
	Status       string    `bson:"status" json:"status"` // "success", "partial", "failed"
	ErrorMessage string    `bson:"error_message,omitempty" json:"error_message,omitempty"`
}

// Validate performs validation on CampaignRequest
func (c *CampaignRequest) Validate() error {
	if strings.TrimSpace(c.TemplateName) == "" {
		return errors.New("template_name is required and cannot be empty")
	}
	if len(c.TemplateName) > 50 {
		return errors.New("template_name cannot exceed 50 characters")
	}
	if c.Department != "" && len(c.Department) > 50 {
		return errors.New("department cannot exceed 50 characters")
	}
	return nil
}

// ValidateEmail validates email format
func ValidateEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

// IsValidDepartment checks if department name is reasonable
func IsValidDepartment(dept string) bool {
	if dept == "" {
		return true // empty is valid (send to all)
	}
	if len(dept) > 50 {
		return false
	}
	// Basic check for reasonable department names
	validChars := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 -"
	for _, char := range dept {
		if !strings.ContainsRune(validChars, char) {
			return false
		}
	}
	return true
}
