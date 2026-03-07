package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/rs/zerolog/log"
	"github.com/yggfiesta/yggfiesta/internal/mail"
)

type ComposeView struct {
	app          *App
	flex         *tview.Flex
	toInput      *tview.InputField
	subjectInput *tview.InputField
	bodyInput    *tview.TextView
}

func NewComposeView(app *App) *ComposeView {
	v := &ComposeView{
		app:          app,
		flex:         tview.NewFlex(),
		toInput:      tview.NewInputField(),
		subjectInput: tview.NewInputField(),
		bodyInput:    tview.NewTextView(),
	}

	v.setupUI()
	return v
}

func (v *ComposeView) setupUI() {
	v.toInput.SetLabel("To: ")
	v.toInput.SetPlaceholder("recipient@yggmail")

	v.subjectInput.SetLabel("Subject: ")
	v.subjectInput.SetPlaceholder("Email subject")

	v.bodyInput.SetBorder(true).SetTitle("Body")
	v.bodyInput.SetScrollable(true)

	form := tview.NewForm()
	form.AddFormItem(v.toInput)
	form.AddFormItem(v.subjectInput)

	v.flex.SetDirection(tview.FlexRow)
	v.flex.AddItem(form, 8, 0, false)
	v.flex.AddItem(v.bodyInput, 0, 1, true)

	v.flex.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEsc {
			v.app.BackToInbox()
		}
		if event.Key() == tcell.KeyCtrlE {
			v.sendEmail()
		}
		return event
	})
}

func (v *ComposeView) SetTo(to string) {
	v.toInput.SetText(to)
}

func (v *ComposeView) SetSubject(subject string) {
	v.subjectInput.SetText(subject)
}

func (v *ComposeView) SetBody(body string) {
	v.bodyInput.SetText(body)
}

func (v *ComposeView) SetReply(original *mail.Email) {
	v.toInput.SetText(original.From)
	if len(original.Subject) < 3 || original.Subject[:3] != "Re:" {
		v.subjectInput.SetText("Re: " + original.Subject)
	} else {
		v.subjectInput.SetText(original.Subject)
	}
}

func (v *ComposeView) sendEmail() {
	to := v.toInput.GetText()
	subject := v.subjectInput.GetText()
	body := v.bodyInput.GetText(false)

	if to == "" || subject == "" {
		log.Warn().Msg("To and subject are required")
		return
	}

	from := v.app.Address
	err := v.app.SmtpClient.Send(from, to, subject, body)
	if err != nil {
		log.Error().Err(err).Msg("Failed to send email")
		return
	}

	log.Info().Msg("Email sent")
	v.app.BackToInbox()
}

func (v *ComposeView) GetRoot() tview.Primitive {
	return v.flex
}
