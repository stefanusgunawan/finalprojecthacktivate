package email

import (
	"fmt"
	"log"
	"os"

	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

func SendEmail(toEmail, subject, plainText, htmlContent string) error {
	sender := os.Getenv("SENDGRID_SENDER")
	if sender == "" {
		return fmt.Errorf("SENDGRID_SENDER not set")
	}

	from := mail.NewEmail("Fat Seal", sender)
	to := mail.NewEmail("", toEmail)

	message := mail.NewSingleEmail(from, subject, to, plainText, htmlContent)
	client := sendgrid.NewSendClient(os.Getenv("SENDGRID_API_KEY"))

	response, err := client.Send(message)
	if err != nil {
		return err
	}

	if response.StatusCode >= 400 {
		log.Printf("SendGrid error: %s", response.Body)
		return fmt.Errorf("failed to send email: %s", response.Body)
	}

	log.Printf("✅ Email sent to %s", toEmail)
	return nil
}
