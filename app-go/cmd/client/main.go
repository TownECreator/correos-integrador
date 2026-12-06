package main

import (
	"log"
	"os"
	"strings"

	"correos-integrador/app-go/internal/cliente"
)

func main() {
	url := strings.TrimSpace(os.Getenv("MAIL_SERVER_URL"))

	if url == "" {
		log.Fatal("Configura la variable de entorno MAIL_SERVER_URL. Consulta README.md")
	}

	ui := cliente.NewConsoleUI(cliente.NewMailClient(url))

	if err := ui.Run(); err != nil {
		log.Print(err)
	}
}
