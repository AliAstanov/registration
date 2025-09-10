package utils

import (
	"log"
	"net/smtp"
)

func SendMail(to []string, otp string) error {
	var (
		fromGmail = "alibekastan1998@gmail.com"
		password  = "jxvg gxlh wrej kgbv"
	)

	smsHost := "smtp.gmail.com"
	port := "587"

	message := []byte("your otp code is\n" + otp)

	byteM := []byte(message)

	auth := smtp.PlainAuth("", fromGmail, password, smsHost)

	err := smtp.SendMail(smsHost+":"+port, auth, fromGmail, to, byteM)

	if err != nil {
		log.Println("Failed send message to email:", err)
		return err
	}

	log.Println("send message soccesfully")

	return nil
}
