package email

import (
	"context"
	"fmt"
	"myfitnessgoals-api/internal/domain"
	contextutils "myfitnessgoals-api/internal/infrastructure/utils"
	"net/url"
	"os"

	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

type Sender interface {
	SendResetPassword(ctx context.Context, email string, token string) error
	// SendRegisterEmail sends the welcome + confirm-your-email message. It is
	// also used for resends and reminders (same template, fresh link).
	SendRegisterEmail(ctx context.Context, firstName, email, confirmToken string) error
}

type sender struct {
	welcomeEmail       string
	transactionalEmail string
	client             *sendgrid.Client
}

func NewSender() Sender {
	return &sender{
		welcomeEmail:       os.Getenv("EMAIL_SENDER_WELCOME"),
		transactionalEmail: os.Getenv("EMAIL_SENDER_TRANSACTIONAL"),
		client:             sendgrid.NewSendClient(os.Getenv("SENDGRID_API_KEY")),
	}
}

func (s *sender) SendRegisterEmail(ctx context.Context, firstName, email, confirmToken string) error {
	from := mail.NewEmail(domain.AppName, s.welcomeEmail)
	to := mail.NewEmail(firstName, email)

	message := mail.NewV3Mail()
	message.SetFrom(from)
	lang := contextutils.GetLanguage(ctx)
	if lang == "hr" {
		message.SetTemplateID("d-2186b21e4cb2424cbe9249a4cd969f7f")
	} else {
		message.SetTemplateID("d-c3bcbbd1fae34d228b5289db3139b653")
	}

	personalization := mail.NewPersonalization()
	personalization.AddTos(to)
	personalization.SetDynamicTemplateData("firstName", firstName)
	personalization.SetDynamicTemplateData("confirmEmailUrl", fmt.Sprintf("%s/%s/confirm-email?token=%s", os.Getenv("FRONTEND_URL"), lang, url.QueryEscape(confirmToken)))

	message.AddPersonalizations(personalization)
	return s.sendMessage(message)

}

func (s *sender) SendResetPassword(ctx context.Context, email, token string) error {
	from := mail.NewEmail(domain.AppName, s.transactionalEmail)
	to := mail.NewEmail("User", email)

	message := mail.NewV3Mail()
	message.SetFrom(from)
	lang := contextutils.GetLanguage(ctx)
	if lang == "hr" {
		message.SetTemplateID("d-e2e6e840022840958599bb0870981c99")
	} else {
		message.SetTemplateID("d-4d6c4c61c0ae42aeac5314429812f5d6")
	}

	resetPasswordUrl := fmt.Sprintf("%s/%s/reset-password/%s", os.Getenv("FRONTEND_URL"), lang, token)

	personalization := mail.NewPersonalization()
	personalization.AddTos(to)
	personalization.SetDynamicTemplateData("resetPasswordUrl", resetPasswordUrl)

	message.AddPersonalizations(personalization)
	return s.sendMessage(message)
}

func (s *sender) sendMessage(message *mail.SGMailV3) error {
	response, err := s.client.Send(message)
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}
	if response.StatusCode >= 400 {
		return fmt.Errorf("sendgrid returned status %d: %s", response.StatusCode, response.Body)
	}

	return nil
}
