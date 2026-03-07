package mail

import (
	"fmt"
	"io"
	"net/smtp"

	"github.com/rs/zerolog/log"
	"github.com/yggfiesta/yggfiesta/internal/config"
)

type SMTPClient struct {
	cfg *config.Config
}

func NewSMTPClient(cfg *config.Config) *SMTPClient {
	return &SMTPClient{cfg: cfg}
}

func (c *SMTPClient) Send(from, to, subject, body string) error {
	log.Debug().Str("from", from).Str("to", to).Str("subject", subject).Msg("Sending email")

	addr := c.cfg.SMTPAddress()

	auth := smtp.PlainAuth("", from, c.cfg.Yggmail.Password, "localhost")

	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s",
		from, to, subject, body)

	err := smtp.SendMail(addr, auth, from, []string{to}, []byte(msg))
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	log.Info().Msg("Email sent successfully")
	return nil
}

func (c *SMTPClient) SendWithHTML(from, to, subject, textBody, htmlBody string) error {
	addr := c.cfg.SMTPAddress()
	auth := smtp.PlainAuth("", from, c.cfg.Yggmail.Password, "localhost")

	boundary := "YggFiestaBoundary123"
	header := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: multipart/alternative; boundary=%s\r\n",
		from, to, subject, boundary)

	part1 := fmt.Sprintf("--%s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s\r\n", boundary, textBody)
	part2 := fmt.Sprintf("--%s\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s\r\n", boundary, htmlBody)
	footer := fmt.Sprintf("--%s--\r\n", boundary)

	msg := header + part1 + part2 + footer

	err := smtp.SendMail(addr, auth, from, []string{to}, []byte(msg))
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	log.Info().Msg("Email sent successfully")
	return nil
}

func (c *SMTPClient) SendReply(original *Email, body string) error {
	subject := original.Subject
	if len(subject) < 3 || subject[:3] != "Re:" {
		subject = "Re: " + subject
	}

	return c.Send(original.To, original.From, subject, body)
}

func (c *SMTPClient) SendForward(original *Email, body string) error {
	subject := original.Subject
	if len(subject) < 4 || subject[:4] != "Fwd:" {
		subject = "Fwd: " + subject
	}

	forwardedBody := fmt.Sprintf("%s\n\n--- Forwarded message ---\nFrom: %s\nTo: %s\nSubject: %s\nDate: %s\n\n%s",
		body, original.From, original.To, original.Subject, original.Date.Format("Mon, 2 Jan 2006 15:04:05 -0700"), original.Body)

	return c.Send("", "", subject, forwardedBody)
}

var _ io.Closer = (*SMTPClient)(nil)

func (c *SMTPClient) Close() error {
	return nil
}
