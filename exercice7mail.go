package main
import (
	"fmt"
	"net/smtp"
)
func main() {
	smtpHost := "smtp.example.com"
	smtpPort := "587"
	user := "slayma680@gmail.com"
	pass := "password"
	to := "slayma680@gmail.com"
	msg := []byte("To: " + to + "\r\nSubject: Alerte\r\n\r\nMessage d'alerte.\r\n")
	auth := smtp.PlainAuth("", user, pass, smtpHost)
	err := smtp.SendMail(smtpHost+":"+smtpPort, auth, user, []string{to}, msg)
	if err != nil { fmt.Println("Erreur:", err); } else { fmt.Println("Email envoyé") }
}
