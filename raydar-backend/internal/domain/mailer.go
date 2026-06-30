package domain

type MailMessage struct {
	From     string
	To       string
	Subject  string
	HTMLBody string
	TextBody string
}

type MailReceipt struct {
	ID       string
	Provider string
}
