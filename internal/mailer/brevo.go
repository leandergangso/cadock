package mailer

import (
	"app/internal/config"
	"context"
	"errors"
	"fmt"
	"net/mail"

	brevo "github.com/getbrevo/brevo-go/lib"
)

func New(token string, name, email string) *Mailer {
	cfg := brevo.NewConfiguration()
	cfg.AddDefaultHeader("api-key", token)
	return &Mailer{
		client: brevo.NewAPIClient(cfg),
	}
}

type Mailer struct {
	client *brevo.APIClient
}

func (m *Mailer) FormatAddr(name, email string) string {
	return fmt.Sprintf("%s <%s>", name, email)
}

type EmailDetails struct {
	From    string
	To      []string
	ReplyTo string
	Subject string
	Text    string
	Html    string
}

func (m *Mailer) SendEmail(ctx context.Context, details EmailDetails) error {
	// DEL:
	fmt.Println(details.Text)
	return nil
	if len(details.To) == 0 {
		return errors.New("requires at least one to-address")
	}
	if details.Subject == "" {
		return errors.New("missing required subject value")
	}
	if details.Text == "" && details.Html == "" {
		return errors.New("both text and html can't be empty")
	}
	fromAddr, err := mail.ParseAddress(details.From)
	if err != nil {
		return err
	}
	var replyAddr *brevo.SendSmtpEmailReplyTo
	if details.ReplyTo != "" {
		addr, err := mail.ParseAddress(details.ReplyTo)
		if err != nil {
			return err
		}
		replyAddr = &brevo.SendSmtpEmailReplyTo{
			Email: addr.Address,
			Name:  addr.Name,
		}
	}
	var toAddrs []brevo.SendSmtpEmailTo
	var addr *mail.Address
	for _, toAddr := range details.To {
		addr, err = mail.ParseAddress(toAddr)
		if err != nil {
			return err
		}
		toAddrs = append(toAddrs, brevo.SendSmtpEmailTo{
			Email: addr.Address,
			Name:  addr.Name,
		})
	}
	_, _, err = m.client.TransactionalEmailsApi.SendTransacEmail(ctx, brevo.SendSmtpEmail{
		Sender: &brevo.SendSmtpEmailSender{
			Name:  fromAddr.Address,
			Email: fromAddr.Name,
		},
		To:          toAddrs,
		HtmlContent: details.Html,
		TextContent: details.Text,
		Subject:     details.Subject,
		ReplyTo:     replyAddr,
		Tags:        []string{config.App.Name},
	})
	if err != nil {
		return err
	}
	return nil
}
