package ui

import (
	"github.com/rivo/tview"
	"github.com/yggfiesta/yggfiesta/internal/mail"
)

type EmailView struct {
	app        *App
	flex       *tview.Flex
	headerText *tview.TextView
	bodyText   *tview.TextView
	email      *mail.Email
}

func NewEmailView(app *App) *EmailView {
	v := &EmailView{
		app:        app,
		flex:       tview.NewFlex(),
		headerText: tview.NewTextView(),
		bodyText:   tview.NewTextView(),
	}

	v.setupUI()
	return v
}

func (v *EmailView) setupUI() {
	v.headerText.SetTitle("Header")
	v.headerText.SetBorder(true)
	v.headerText.SetDynamicColors(true)

	v.bodyText.SetTitle("Body")
	v.bodyText.SetBorder(true)
	v.bodyText.SetScrollable(true)
	v.bodyText.SetDynamicColors(true)

	v.flex.SetDirection(tview.FlexRow)
	v.flex.AddItem(v.headerText, 10, 0, true)
	v.flex.AddItem(v.bodyText, 0, 1, false)
}

func (v *EmailView) SetEmail(email *mail.Email, folder string) {
	v.email = email

	header := "[bold]From:[white] " + email.From + "\n"
	header += "[bold]To:[white] " + email.To + "\n"
	header += "[bold]Subject:[white] " + email.Subject + "\n"
	header += "[bold]Date:[white] " + email.Date.Format("Mon, 2 Jan 2006 15:04:05 -0700") + "\n"

	v.headerText.SetText(header)
	v.bodyText.SetText(email.Body)
}

func (v *EmailView) GetRoot() tview.Primitive {
	return v.flex
}
