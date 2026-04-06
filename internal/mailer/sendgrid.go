	package mailer

	import (
		"fmt"
		"log"
		"os"

		"github.com/sendgrid/sendgrid-go"
		"github.com/sendgrid/sendgrid-go/helpers/mail"

		"campaign-mailer/internal/models"
	)

	// SendCampaign sends the campaign to all provided employees.
	// In sandbox mode (SENDGRID_SANDBOX=true) it logs what would be sent
	// without making any real API call — safe for local and dev testing.
	func SendCampaign(req models.CampaignRequest, employees []models.Employee) (int, error) {
		if len(employees) == 0 {
			return 0, fmt.Errorf("no employees to send to")
		}

		// ── Sandbox mode ─────────────────────────────────────────────────────────
		if os.Getenv("SENDGRID_SANDBOX") == "true" {
			log.Println("=== SANDBOX MODE — no emails will be sent ===")
			for _, emp := range employees {
				log.Printf("  Would send → %s <%s> [%s]", emp.Name, emp.Email, emp.Department)
			}
			log.Printf("  Subject  : %s", req.Subject)
			log.Printf("  Sender   : %s", req.SenderName)
			log.Printf("  Total    : %d recipients", len(employees))
			log.Println("=============================================")
			return len(employees), nil
		}

		// ── Production: real SendGrid API call ───────────────────────────────────
		apiKey := os.Getenv("SENDGRID_API_KEY")
		fromEmail := os.Getenv("SENDGRID_FROM_EMAIL")

		if apiKey == "" || fromEmail == "" {
			return 0, fmt.Errorf("SENDGRID_API_KEY and SENDGRID_FROM_EMAIL must be set")
		}

		from := mail.NewEmail(req.SenderName, fromEmail)
		message := mail.NewV3Mail()
		message.SetFrom(from)
		message.Subject = req.Subject

		// Both plain text and HTML content — email clients pick the best one
		message.AddContent(mail.NewContent("text/plain", req.Body))
		message.AddContent(mail.NewContent("text/html", req.HTMLBody))

		// Personalization: each employee gets their own "To" field.
		// They are not exposed to other recipients (unlike BCC or CC blasts).
		p := mail.NewPersonalization()
		for _, emp := range employees {
			p.AddTos(mail.NewEmail(emp.Name, emp.Email))
		}
		message.AddPersonalizations(p)

		client := sendgrid.NewSendClient(apiKey)
		response, err := client.Send(message)
		if err != nil {
			return 0, fmt.Errorf("sendgrid send error: %w", err)
		}

		// SendGrid returns 202 Accepted on success
		if response.StatusCode >= 400 {
			return 0, fmt.Errorf("sendgrid rejected request: status %d — %s",
				response.StatusCode, response.Body)
		}

	// SendIndividualEmail sends a single email to one employee.
	// In sandbox mode (SENDGRID_SANDBOX=true) it logs what would be sent
	// without making any real API call — safe for local and dev testing.
	func SendIndividualEmail(req models.CampaignRequest, employee models.Employee) (int, error) {
		// ── Sandbox mode ─────────────────────────────────────────────────────────
		if os.Getenv("SENDGRID_SANDBOX") == "true" {
			log.Printf("=== SANDBOX MODE — no email will be sent ===")
			log.Printf("  Would send → %s <%s>", employee.Name, employee.Email)
			log.Printf("  Subject    : %s", req.Subject)
			log.Printf("  Sender     : %s", req.SenderName)
			log.Println("=============================================")
			return 1, nil
		}

		// ── Production: real SendGrid API call ───────────────────────────────────
		apiKey := os.Getenv("SENDGRID_API_KEY")
		fromEmail := os.Getenv("SENDGRID_FROM_EMAIL")

		if apiKey == "" || fromEmail == "" {
			return 0, fmt.Errorf("SENDGRID_API_KEY and SENDGRID_FROM_EMAIL must be set")
		}

		from := mail.NewEmail(req.SenderName, fromEmail)
		message := mail.NewV3Mail()
		message.SetFrom(from)
		message.Subject = req.Subject

		// Both plain text and HTML content — email clients pick the best one
		message.AddContent(mail.NewContent("text/plain", req.Body))
		if req.HTMLBody != "" {
			message.AddContent(mail.NewContent("text/html", req.HTMLBody))
		}

		// Personalization: send to this specific employee
		p := mail.NewPersonalization()
		p.AddTos(mail.NewEmail(employee.Name, employee.Email))
		message.AddPersonalizations(p)

		client := sendgrid.NewSendClient(apiKey)
		response, err := client.Send(message)
		if err != nil {
			return 0, fmt.Errorf("sendgrid send error: %w", err)
		}

		// SendGrid returns 202 Accepted on success
		if response.StatusCode >= 400 {
			return 0, fmt.Errorf("sendgrid rejected request: status %d — %s",
				response.StatusCode, response.Body)
		}

		log.Printf("Individual email sent via SendGrid: %s <%s>, subject: %s",
			employee.Name, employee.Email, req.Subject)

		return 1, nil
	}
