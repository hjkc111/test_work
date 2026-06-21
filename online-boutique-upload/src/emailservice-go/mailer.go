package main

import (
	"crypto/tls"
	"fmt"
	
	"net/smtp"

	log "github.com/sirupsen/logrus"
)

type Mailer struct {
	host, port, username, password, recipient string
}

func NewMailer(host, port, user, pass, recipient string) *Mailer {
	return &Mailer{host: host, port: port, username: user, password: pass, recipient: recipient}
}

func (m *Mailer) Send(to, subject, body string) error {
	if to == "" {
		to = m.recipient
	}
	from := m.username
	msg := fmt.Sprintf("From: Online Boutique <%s>\r\nTo: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		from, to, subject, body)

	addr := fmt.Sprintf("%s:%s", m.host, m.port)

	// Direct TLS connection (port 465)
	tlsConfig := &tls.Config{ServerName: m.host}
	conn, err := tls.Dial("tcp", addr, tlsConfig)
	if err != nil {
		return fmt.Errorf("TLS connect failed: %w", err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, m.host)
	if err != nil {
		return fmt.Errorf("SMTP client failed: %w", err)
	}
	defer client.Quit()

	auth := smtp.PlainAuth("", m.username, m.password, m.host)
	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("SMTP auth failed: %w", err)
	}

	if err := client.Mail(from); err != nil {
		return fmt.Errorf("MAIL FROM failed: %w", err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("RCPT TO failed: %w", err)
	}

	wc, err := client.Data()
	if err != nil {
		return fmt.Errorf("DATA failed: %w", err)
	}
	wc.Write([]byte(msg))
	wc.Close()

	log.Infof("Email sent to %s: %s", to, subject)
	return nil
}

// net import used by tls.Dial
