package mails

import (
	"context"
	"net"
	"net/smtp"
	"slices"
	"strconv"

	"go.laravel.com/mail"
)

// SMTP sends email over plain SMTP, such as to a local Mailpit.
type SMTP struct {
	Host string
	Port int
}

func (s SMTP) Send(ctx context.Context, email *mail.Email) error {
	var recipients []string
	for _, address := range slices.Concat(email.To, email.CC, email.BCC) {
		recipients = append(recipients, address.Email)
	}

	message, err := email.MIME(ctx)
	if err != nil {
		return err
	}

	return smtp.SendMail(net.JoinHostPort(s.Host, strconv.Itoa(s.Port)), nil, email.From.Email, recipients, message)
}
