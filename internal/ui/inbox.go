package ui

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/rs/zerolog/log"
	"github.com/yggfiesta/yggfiesta/internal/mail"
)

type InboxView struct {
	app        *App
	flex       *tview.Flex
	folderList *tview.List
	emailList  *tview.TextView
	folders    []string
	emails     []mail.Email
}

func NewInboxView(app *App) *InboxView {
	v := &InboxView{
		app:        app,
		folders:    []string{"INBOX", "Sent", "Drafts", "Trash"},
		flex:       tview.NewFlex(),
		folderList: tview.NewList(),
		emailList:  tview.NewTextView(),
	}

	v.setupUI()
	return v
}

func (v *InboxView) setupUI() {
	v.folderList.SetTitle("Folders")
	v.folderList.SetBorder(true)
	v.folderList.SetSelectedFunc(v.onFolderSelected)

	for _, folder := range v.folders {
		v.folderList.AddItem(folder, "", 0, nil)
	}
	v.folderList.SetCurrentItem(0)

	v.emailList.SetTitle("Emails")
	v.emailList.SetBorder(true)
	v.emailList.SetDynamicColors(true)
	v.emailList.SetScrollable(true)

	v.flex.SetDirection(tview.FlexColumn)
	v.flex.AddItem(v.folderList, 20, 0, true)
	v.flex.AddItem(v.emailList, 0, 1, false)

	v.flex.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyRune {
			switch event.Rune() {
			case 'c':
				v.app.ShowCompose("", "", "", false)
			case 'q':
				v.app.Stop()
			}
		}
		if event.Key() == tcell.KeyEsc {
			v.app.Stop()
		}
		return event
	})
}

func (v *InboxView) onFolderSelected(index int, mainText, secondaryText string, shortcut rune) {
	folder := v.folders[index]
	v.app.CurrentFolder = folder
	v.Refresh()
}

func (v *InboxView) Refresh() {
	folder := v.app.CurrentFolder
	if folder == "" {
		folder = "INBOX"
	}

	v.emailList.Clear()

	emails, err := v.app.ImapClient.GetEmails(folder, 50)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get emails")
		fmt.Fprintf(v.emailList, "[red]Failed to load emails: %v[white]", err)
		return
	}

	v.emails = emails

	if len(emails) == 0 {
		fmt.Fprintf(v.emailList, "[yellow]No emails in %s[white]", folder)
		return
	}

	for _, email := range emails {
		readStatus := " "
		if !email.Seen {
			readStatus = "*"
		}
		from := email.From
		if len(from) > 30 {
			from = from[:30]
		}
		subject := email.Subject
		if len(subject) > 40 {
			subject = subject[:40]
		}
		if subject == "" {
			subject = "(no subject)"
		}
		fmt.Fprintf(v.emailList, "%s[bold]%s[white] %s\n", readStatus, from, subject)
	}
}

func (v *InboxView) GetRoot() tview.Primitive {
	return v.flex
}
