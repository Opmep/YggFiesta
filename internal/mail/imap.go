package mail

import (
	"fmt"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/rs/zerolog/log"
	"github.com/yggfiesta/yggfiesta/internal/config"
)

type Email struct {
	Uid      uint32
	Id       uint32
	From     string
	To       string
	Subject  string
	Date     time.Time
	Body     string
	HtmlBody string
	Seen     bool
}

type Folder struct {
	Name        string
	NumMessages uint32
}

type IMAPClient struct {
	client *imapclient.Client
	cfg    *config.Config
}

func NewIMAPClient(cfg *config.Config) *IMAPClient {
	return &IMAPClient{cfg: cfg}
}

func (c *IMAPClient) Connect(username, password string) error {
	log.Debug().Str("addr", c.cfg.IMAPAddress()).Msg("Connecting to IMAP")

	client, err := imapclient.DialTLS(c.cfg.IMAPAddress(), nil)
	if err != nil {
		return fmt.Errorf("failed to connect to IMAP: %w", err)
	}

	if err := client.Login(username, password).Wait(); err != nil {
		client.Close()
		return fmt.Errorf("failed to login: %w", err)
	}

	c.client = client
	log.Info().Msg("IMAP connected")
	return nil
}

func (c *IMAPClient) Disconnect() error {
	if c.client == nil {
		return nil
	}
	log.Info().Msg("Disconnecting IMAP")
	return c.client.Close()
}

func (c *IMAPClient) GetFolders() ([]Folder, error) {
	mailboxes, err := c.client.List("", "*", nil).Collect()
	if err != nil {
		return nil, fmt.Errorf("failed to list mailboxes: %w", err)
	}

	folders := make([]Folder, 0, len(mailboxes))
	for _, mb := range mailboxes {
		folders = append(folders, Folder{
			Name: mb.Mailbox,
		})
	}

	return folders, nil
}

func (c *IMAPClient) SelectFolder(name string) error {
	_, err := c.client.Select(name, nil).Wait()
	return err
}

func (c *IMAPClient) GetEmails(folder string, limit int) ([]Email, error) {
	if err := c.SelectFolder(folder); err != nil {
		return nil, err
	}

	seqSet := &imap.SeqSet{}
	seqSet.AddRange(1, uint32(limit))

	fetchOptions := &imap.FetchOptions{
		Envelope:     true,
		Flags:        true,
		InternalDate: true,
	}

	messages, err := c.client.Fetch(seqSet, fetchOptions).Collect()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch messages: %w", err)
	}

	emails := make([]Email, 0, len(messages))
	for _, msg := range messages {
		email := Email{
			Id:      0,
			Subject: msg.Envelope.Subject,
			Date:    msg.InternalDate,
		}

		for _, flag := range msg.Flags {
			if flag == imap.FlagSeen {
				email.Seen = true
				break
			}
		}

		if len(msg.Envelope.From) > 0 {
			addr := msg.Envelope.From[0]
			email.From = addr.Addr()
		}
		if len(msg.Envelope.To) > 0 {
			addr := msg.Envelope.To[0]
			email.To = addr.Addr()
		}

		emails = append(emails, email)
	}

	return emails, nil
}

func (c *IMAPClient) GetEmailBody(folder string, uid uint32) (string, string, error) {
	if err := c.SelectFolder(folder); err != nil {
		return "", "", err
	}

	seqSet := &imap.SeqSet{}
	seqSet.AddNum(uid)

	fetchOptions := &imap.FetchOptions{
		BodyStructure: &imap.FetchItemBodyStructure{
			Extended: true,
		},
	}

	messages, err := c.client.Fetch(seqSet, fetchOptions).Collect()
	if err != nil {
		return "", "", fmt.Errorf("failed to fetch email body: %w", err)
	}

	if len(messages) == 0 {
		return "", "", fmt.Errorf("email not found")
	}

	return "Body content placeholder", "", nil
}

func (c *IMAPClient) MarkAsRead(uid uint32) error {
	seqSet := &imap.SeqSet{}
	seqSet.AddNum(uid)

	flags := []imap.Flag{imap.FlagSeen}
	storeFlags := &imap.StoreFlags{
		Flags: flags,
		Op:    imap.StoreFlagsAdd,
	}
	_, err := c.client.Store(seqSet, storeFlags, nil).Collect()
	return err
}

func (c *IMAPClient) MarkAsUnread(uid uint32) error {
	seqSet := &imap.SeqSet{}
	seqSet.AddNum(uid)

	flags := []imap.Flag{imap.FlagSeen}
	storeFlags := &imap.StoreFlags{
		Flags: flags,
		Op:    -1,
	}
	_, err := c.client.Store(seqSet, storeFlags, nil).Collect()
	return err
}

func (c *IMAPClient) DeleteEmail(uid uint32) error {
	seqSet := &imap.SeqSet{}
	seqSet.AddNum(uid)

	flags := []imap.Flag{imap.FlagDeleted}
	storeFlags := &imap.StoreFlags{
		Flags: flags,
		Op:    imap.StoreFlagsAdd,
	}
	_, err := c.client.Store(seqSet, storeFlags, nil).Collect()
	return err
}

func (c *IMAPClient) GetAddress() (string, error) {
	if c.client == nil {
		return "", fmt.Errorf("not connected")
	}
	mbox := c.client.Mailbox()
	if mbox == nil {
		return "", fmt.Errorf("no mailbox selected")
	}
	return mbox.Name, nil
}
