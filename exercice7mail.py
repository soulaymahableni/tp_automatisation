#!/usr/bin/env python3
import smtplib
from email.message import EmailMessage

SMTP_HOST = "smtp.example.com"
SMTP_PORT = 587
SMTP_USER = "slayma680@gmail.com"
SMTP_PASS = "*********"

msg = EmailMessage()
msg["From"] = SMTP_USER
msg["To"] = "slayma680@gmail.com"
msg["Subject"] = "Alerte automatique"
msg.set_content("Ceci est un message d'alerte.")

with smtplib.SMTP(SMTP_HOST, SMTP_PORT, timeout=10) as s:
    s.starttls()
    s.login(SMTP_USER, SMTP_PASS)
    s.send_message(msg)
    print("Email envoyé")
