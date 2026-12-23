package main

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"os"
	"strconv"
	"strings"
	"time"
)

type smtpConfig struct {
	host       string
	port       string
	username   string
	password   string
	from       mail.Address
	recipients []*mail.Address
}

var rsvpEmailNotifier = sendRSVPNotificationEmail

func sendRSVPNotificationEmail(rsvp RSVP) error {
	config, enabled, err := smtpConfigFromEnv()
	if err != nil {
		return err
	}
	if !enabled {
		return nil
	}

	return sendSMTPMessage(config, buildRSVPNotification(config, rsvp))
}

func smtpConfigFromEnv() (smtpConfig, bool, error) {
	host := strings.TrimSpace(os.Getenv("SMTP_HOST"))
	port := strings.TrimSpace(os.Getenv("SMTP_PORT"))
	username := strings.TrimSpace(os.Getenv("SMTP_USERNAME"))
	password := os.Getenv("SMTP_PASSWORD")
	fromValue := strings.TrimSpace(os.Getenv("SMTP_FROM"))
	toValue := strings.TrimSpace(os.Getenv("RSVP_NOTIFICATION_TO"))

	if host == "" && port == "" && username == "" && password == "" && fromValue == "" && toValue == "" {
		return smtpConfig{}, false, nil
	}
	if host == "" || fromValue == "" || toValue == "" {
		return smtpConfig{}, false, fmt.Errorf("SMTP_HOST, SMTP_FROM, and RSVP_NOTIFICATION_TO are required to enable RSVP email notifications")
	}
	if strings.ContainsAny(host, "\r\n/") {
		return smtpConfig{}, false, fmt.Errorf("SMTP_HOST is invalid")
	}
	if port == "" {
		port = "587"
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return smtpConfig{}, false, fmt.Errorf("SMTP_PORT must be a valid TCP port")
	}
	if (username == "") != (password == "") {
		return smtpConfig{}, false, fmt.Errorf("SMTP_USERNAME and SMTP_PASSWORD must be configured together")
	}

	from, err := parseSMTPAddress(fromValue, "SMTP_FROM")
	if err != nil {
		return smtpConfig{}, false, err
	}
	if strings.ContainsAny(toValue, "\r\n") {
		return smtpConfig{}, false, fmt.Errorf("RSVP_NOTIFICATION_TO contains an invalid address")
	}
	recipients, err := mail.ParseAddressList(toValue)
	if err != nil || len(recipients) == 0 {
		return smtpConfig{}, false, fmt.Errorf("RSVP_NOTIFICATION_TO must contain one or more valid email addresses")
	}

	return smtpConfig{
		host:       host,
		port:       strconv.Itoa(portNumber),
		username:   username,
		password:   password,
		from:       *from,
		recipients: recipients,
	}, true, nil
}

func parseSMTPAddress(value, name string) (*mail.Address, error) {
	if strings.ContainsAny(value, "\r\n") {
		return nil, fmt.Errorf("%s contains an invalid email address", name)
	}
	address, err := mail.ParseAddress(value)
	if err != nil {
		return nil, fmt.Errorf("%s must be a valid email address", name)
	}
	return address, nil
}

func sendSMTPMessage(config smtpConfig, message []byte) error {
	connection, err := net.DialTimeout("tcp", net.JoinHostPort(config.host, config.port), 15*time.Second)
	if err != nil {
		return fmt.Errorf("connect to SMTP server: %w", err)
	}
	defer connection.Close()
	if err := connection.SetDeadline(time.Now().Add(15 * time.Second)); err != nil {
		return fmt.Errorf("set SMTP deadline: %w", err)
	}

	client, err := smtp.NewClient(connection, config.host)
	if err != nil {
		return fmt.Errorf("start SMTP session: %w", err)
	}
	defer client.Close()

	if ok, _ := client.Extension("STARTTLS"); !ok {
		return fmt.Errorf("SMTP server does not support required STARTTLS encryption")
	}
	if err := client.StartTLS(&tls.Config{
		ServerName: config.host,
		MinVersion: tls.VersionTLS12,
	}); err != nil {
		return fmt.Errorf("start SMTP TLS: %w", err)
	}

	if config.username != "" {
		if err := client.Auth(smtp.PlainAuth("", config.username, config.password, config.host)); err != nil {
			return fmt.Errorf("authenticate with SMTP server: %w", err)
		}
	}
	if err := client.Mail(config.from.Address); err != nil {
		return fmt.Errorf("set SMTP sender: %w", err)
	}
	for _, recipient := range config.recipients {
		if err := client.Rcpt(recipient.Address); err != nil {
			return fmt.Errorf("set SMTP recipient: %w", err)
		}
	}

	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("start SMTP message: %w", err)
	}
	if _, err := writer.Write(message); err != nil {
		_ = writer.Close()
		return fmt.Errorf("write SMTP message: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("finish SMTP message: %w", err)
	}
	if err := client.Quit(); err != nil {
		return fmt.Errorf("close SMTP session: %w", err)
	}
	return nil
}

func buildRSVPNotification(config smtpConfig, rsvp RSVP) []byte {
	var body strings.Builder
	fmt.Fprintf(&body, "Invitation: %s (%s)\r\n", rsvp.Code, singleLine(rsvp.CoupleName))
	fmt.Fprintf(&body, "Submitted: %s\r\n", rsvp.SubmittedAt.Format(time.RFC1123))
	fmt.Fprintf(&body, "Attending: %d guest(s)\r\n\r\n", rsvp.GuestCount)

	for _, guest := range rsvp.Guests {
		status := "not attending"
		if guest.Attending {
			status = "attending"
			if guest.ArrivalDay != "" {
				status += ", arriving " + guest.ArrivalDay
			}
			if guest.DepartureDay != "" {
				status += ", departing " + guest.DepartureDay
			}
		}
		fmt.Fprintf(&body, "- %s: %s\r\n", singleLine(guest.Name), status)
		if guest.Allergies != "" {
			fmt.Fprintf(&body, "  Allergies/dietary needs: %s\r\n", singleLine(guest.Allergies))
		}
	}

	fmt.Fprintf(&body, "\r\nAccommodation: %s\r\n", singleLine(rsvp.Accommodation))
	fmt.Fprintf(&body, "\r\nMessage:\r\n%s\r\n", strings.ReplaceAll(strings.ReplaceAll(rsvp.Message, "\r\n", "\n"), "\n", "\r\n"))

	message := strings.Builder{}
	recipients := make([]string, len(config.recipients))
	for i, recipient := range config.recipients {
		recipients[i] = recipient.String()
	}
	fmt.Fprintf(&message, "From: %s\r\n", config.from.String())
	fmt.Fprintf(&message, "To: %s\r\n", strings.Join(recipients, ", "))
	fmt.Fprint(&message, "Subject: New wedding RSVP received\r\n")
	fmt.Fprint(&message, "MIME-Version: 1.0\r\n")
	fmt.Fprint(&message, "Content-Type: text/plain; charset=UTF-8\r\n")
	fmt.Fprint(&message, "Content-Transfer-Encoding: 8bit\r\n\r\n")
	message.WriteString(body.String())
	return []byte(message.String())
}

func singleLine(value string) string {
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(value)
}
