// Package mailer envía correos transaccionales por SMTP (opcional).
package mailer

import (
	"fmt"
	"net/smtp"
	"strings"
)

type Mailer struct{ host, port, user, pass, from string }

func New(host, port, user, pass, from string) *Mailer {
	return &Mailer{host: host, port: port, user: user, pass: pass, from: from}
}

// Enabled indica si hay SMTP configurado.
func (m *Mailer) Enabled() bool { return m != nil && m.host != "" && m.from != "" }

func clean(s string) string { return strings.NewReplacer("\r", "", "\n", "").Replace(s) }

func (m *Mailer) SendResetCode(to, name, code string, minutes int) error {
	if !m.Enabled() {
		return fmt.Errorf("SMTP no configurado")
	}
	body := fmt.Sprintf("Hola %s,\r\n\r\nTu código de verificación de MONIQ es: %s\r\nCaduca en %d minutos. Si no lo solicitaste, ignora este mensaje.\r\n", clean(name), code, minutes)
	msg := "From: " + clean(m.from) + "\r\nTo: " + clean(to) + "\r\nSubject: Tu código de verificación de MONIQ\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n" + body
	var a smtp.Auth
	if m.user != "" {
		a = smtp.PlainAuth("", m.user, m.pass, m.host)
	}
	return smtp.SendMail(m.host+":"+m.port, a, m.from, []string{to}, []byte(msg))
}
