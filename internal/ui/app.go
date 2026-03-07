package ui

import (
	"fmt"

	"github.com/rivo/tview"
	"github.com/rs/zerolog/log"
	"github.com/yggfiesta/yggfiesta/internal/config"
	"github.com/yggfiesta/yggfiesta/internal/mail"
)

type App struct {
	*tview.Application
	Cfg           *config.Config
	ImapClient    *mail.IMAPClient
	SmtpClient    *mail.SMTPClient
	pages         *tview.Pages
	Address       string
	CurrentFolder string
}

func NewApp(cfg *config.Config) *App {
	app := &App{
		Application:   tview.NewApplication(),
		Cfg:           cfg,
		ImapClient:    mail.NewIMAPClient(cfg),
		SmtpClient:    mail.NewSMTPClient(cfg),
		CurrentFolder: "INBOX",
	}

	app.pages = tview.NewPages()

	return app
}

func (a *App) Start() error {
	if err := a.ImapClient.Connect(a.Cfg.Yggmail.Password, a.Cfg.Yggmail.Password); err != nil {
		log.Error().Err(err).Msg("Failed to connect to IMAP")
		return fmt.Errorf("failed to connect to IMAP: %w", err)
	}

	addr, err := a.ImapClient.GetAddress()
	if err != nil {
		log.Error().Err(err).Msg("Failed to get address")
		return fmt.Errorf("failed to get address: %w", err)
	}
	a.Address = addr

	inboxView := NewInboxView(a)
	a.pages.AddPage("inbox", inboxView.GetRoot(), true, true)

	emailView := NewEmailView(a)
	a.pages.AddPage("email", emailView.GetRoot(), false, false)

	composeView := NewComposeView(a)
	a.pages.AddPage("compose", composeView.GetRoot(), false, false)

	inboxView.Refresh()

	a.Application.SetRoot(a.pages, true)
	return a.Application.Run()
}

func (a *App) Stop() error {
	log.Info().Msg("Stopping application")
	if a.ImapClient != nil {
		a.ImapClient.Disconnect()
	}
	return nil
}

func (a *App) ShowEmail(folder string, email *mail.Email) {
	a.CurrentFolder = folder
	a.pages.SwitchToPage("email")
}

func (a *App) ShowCompose(to, subject, body string, isReply bool) {
	a.pages.SwitchToPage("compose")
}

func (a *App) BackToInbox() {
	a.pages.SwitchToPage("inbox")
}
