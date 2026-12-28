package wneessengomail

import (
	"bytes"
	"context"
	"greenlight/config"
	"greenlight/modules/mailer/app/templates"
	ht "html/template"
	tt "text/template"
	"time"

	"github.com/wneessen/go-mail"
)

type WneessenGomailMailerRepository struct {
	client *mail.Client
}

// SendEmail implements [app.MailerRepository].
func (w *WneessenGomailMailerRepository) SendEmail(
	ctx context.Context,
	sender string,
	recepient string,
	templateFile string,
	data any,
) error {
	textTmpl, err := tt.ParseFS(templates.TemplateFS, templateFile)
	if err != nil {
		return err
	}

	subject := new(bytes.Buffer)
	err = textTmpl.ExecuteTemplate(subject, "subject", data)
	if err != nil {
		return err
	}

	plainBody := new(bytes.Buffer)
	err = textTmpl.ExecuteTemplate(plainBody, "plainBody", data)
	if err != nil {
		return err
	}

	htmlTmpl, err := ht.ParseFS(templates.TemplateFS, templateFile)
	if err != nil {
		return err
	}

	htmlBody := new(bytes.Buffer)
	err = htmlTmpl.ExecuteTemplate(htmlBody, "htmlBody", data)
	if err != nil {
		return err
	}

	msg := mail.NewMsg()
	err = msg.To(recepient)
	if err != nil {
		return err
	}
	err = msg.From(sender)
	if err != nil {
		return err
	}

	msg.Subject(subject.String())
	msg.SetBodyString(mail.TypeTextPlain, plainBody.String())
	msg.AddAlternativeString(mail.TypeTextHTML, htmlBody.String())

	for i := range 3 {
		err = w.client.DialAndSend(msg)
		if err == nil {
			return nil
		}

		if i != 3 {
			time.Sleep(500 * time.Millisecond)
		}
	}

	return err
}

func NewWneessenGomailMailerRepository(config config.Config) (*WneessenGomailMailerRepository, error) {
	client, err := mail.NewClient(
		config.Smtp.Host,
		mail.WithSMTPAuth(mail.SMTPAuthLogin),
		mail.WithPort(config.Smtp.Port),
		mail.WithUsername(config.Smtp.Username),
		mail.WithPassword(config.Smtp.Password),
		mail.WithTimeout(5*time.Second),
	)
	if err != nil {
		return nil, err
	}

	return &WneessenGomailMailerRepository{client: client}, nil
}
