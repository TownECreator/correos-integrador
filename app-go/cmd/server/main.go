package main

import (
	"context"
	"encoding/hex"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"correos-integrador/app-go/internal/servidor"
	"correos-integrador/app-go/internal/webui"
)

func main() {
	addr := strings.TrimSpace(os.Getenv("MAIL_ADDR"))
	authURL := strings.TrimSpace(os.Getenv("MAIL_AUTH_URL"))

	if addr == "" {
		log.Fatal("Configura MAIL_ADDR. Consulta README.md")
	}

	if authURL == "" {
		log.Fatal("Configura MAIL_AUTH_URL. Consulta README.md")
	}

	dataPath := setting("MAIL_DATA_PATH", "data/messages.json")
	logPath := setting("MAIL_LOG_PATH", "data/activity.jsonl")

	keyHex := strings.TrimSpace(os.Getenv("MAIL_ENCRYPTION_KEY"))
	mailKey, err := hex.DecodeString(keyHex)

	if err != nil || len(mailKey) != 32 {
		log.Fatal("Configura MAIL_ENCRYPTION_KEY con 64 caracteres hexadecimales. Consulta README.md")
	}

	storage, err := servidor.NewEncryptedStorage(dataPath, mailKey)

	if err != nil {
		log.Fatal("No se puede abrir el almacenamiento: ", err)
	}

	mail := servidor.NewMailServer(
		storage,
		servidor.NewAuthClient(authURL),
		servidor.NewActivityLog(logPath),
	)

	srv := &http.Server{
		Addr:              addr,
		Handler:           servidor.RecoverHTTP(webui.Handler(mail.Handlers)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	shutdown, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	defer stop()

	go func() {
		if !servidor.RunSafely(func() {
			<-shutdown.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := srv.Shutdown(ctx); err != nil {
				log.Print("[ERROR] Cierre controlado incompleto; cerrando conexiones")
				_ = srv.Close()
			}
		}) {
			// If graceful shutdown itself panics, close the server instead.
			_ = srv.Close()
		}
	}()

	log.Printf(
		"Servidor Go escuchando en %s (FastAPI: %s)",
		addr,
		authURL,
	)

	certPath := os.Getenv("MAIL_TLS_CERT")
	tlsKeyPath := os.Getenv("MAIL_TLS_KEY")

	if (certPath == "") != (tlsKeyPath == "") {
		log.Fatal("Configura ambos MAIL_TLS_CERT y MAIL_TLS_KEY")
	}

	scheme := "http"
	if certPath != "" {
		scheme = "https"
	}
	mostrarDirecciones(scheme, addr)
	if certPath != "" {
		err = srv.ListenAndServeTLS(certPath, tlsKeyPath)
	} else {
		err = srv.ListenAndServe()
	}

	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func setting(name, fallback string) string {
	value := strings.TrimSpace(os.Getenv(name))

	if value == "" {
		return fallback
	}

	return value
}

func mostrarDirecciones(scheme, addr string) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		log.Printf("Cliente web: %s://%s/web/", scheme, addr)
		return
	}

	if host != "" && host != "0.0.0.0" && host != "::" {
		log.Printf("Cliente web: %s://%s/web/", scheme, addr)
		return
	}

	log.Printf("Acceso desde este equipo: %s://localhost:%s/web/", scheme, port)

	interfaces, err := net.Interfaces()
	if err != nil {
		log.Print("No se pudieron detectar las direcciones de red.")
		return
	}

	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addresses, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, address := range addresses {
			ip, _, err := net.ParseCIDR(address.String())
			if err != nil || ip.To4() == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
				continue
			}

			log.Printf("Acceso desde otros equipos (%s): %s://%s:%s/web/",
				iface.Name, scheme, ip.String(), port)
		}
	}
}
