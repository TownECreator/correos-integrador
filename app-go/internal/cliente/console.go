package cliente

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"correos-integrador/app-go/internal/modelos"

	"golang.org/x/term"
)

type LocalMailbox struct {
	cachedMessages []modelos.Message
}

func (b *LocalMailbox) DisplayInbox(messages []modelos.Message) {
	b.cachedMessages = messages
	if len(messages) == 0 {
		fmt.Println("Tu bandeja de entrada está vacía. ¡No tienes mensajes pendientes!")
		return
	}
	fmt.Println("\nBANDEJA DE ENTRADA")
	for _, m := range messages {
		state := "[NUEVO]"
		if m.Read {
			state = "[LEÍDO]"
		}
		fmt.Printf("ID: %s | De: %-14s | %s | %s | %s\n", m.ID, m.Sender, m.Subject, m.Timestamp.Local().Format("02/01 15:04"), state)
	}
}

func (b *LocalMailbox) DisplaySent(messages []modelos.Message) {
	b.cachedMessages = messages
	if len(messages) == 0 {
		fmt.Println("Todavía no has enviado mensajes. Elige la opción 3 para redactar uno.")
		return
	}
	fmt.Println("\nMENSAJES ENVIADOS")
	for _, m := range messages {
		fmt.Printf("ID: %s | Para: %-12s | %s | %s\n", m.ID, m.Receiver, m.Subject, m.Timestamp.Local().Format("02/01 15:04"))
	}
}

type ConsoleUI struct {
	client  *MailClient
	mailbox *LocalMailbox
	in      *bufio.Reader
}

func NewConsoleUI(client *MailClient) *ConsoleUI {
	return &ConsoleUI{client: client, mailbox: &LocalMailbox{}, in: bufio.NewReader(os.Stdin)}
}

func (ui *ConsoleUI) ask(text string) (string, error) {
	fmt.Print(text)
	line, err := ui.in.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}
	if err == io.EOF && len(line) == 0 {
		return "", io.EOF
	}
	return strings.TrimSpace(line), nil
}

func (ui *ConsoleUI) ShowError(err error) {
	if err == nil {
		return
	}
	fmt.Println("[ERROR]", err)
	message := strings.ToLower(err.Error())
	switch {
	case strings.Contains(message, "credenciales inválidas"):
		fmt.Println("No fue posible iniciar sesión. Comprueba tu nombre de usuario y contraseña.")
	case strings.Contains(message, "cuenta bloqueada"):
		fmt.Println("Espera cinco minutos antes de volver a ingresar. Si necesitas ayuda, consulta al administrador.")
	case strings.Contains(message, "servicio de autenticación"):
		fmt.Println("Comprueba que FastAPI esté iniciado en la terminal del puerto 8000.")
	case strings.Contains(message, "no se pudo conectar"):
		fmt.Println("Verifica que el servidor Go esté encendido y vuelve a intentarlo.")
	case strings.Contains(message, "sesión inválida"):
		fmt.Println("Tu sesión terminó. Inicia sesión nuevamente para continuar.")
		ui.client.token, ui.client.username, ui.client.role = "", "", ""
	case strings.Contains(message, "mensaje no encontrado"):
		fmt.Println("Revisa el ID del mensaje o consulta tu bandeja para copiar el correcto.")
	case strings.Contains(message, "no tienes permiso"):
		fmt.Println("Por seguridad, solo puedes consultar mensajes de tu propio buzón.")
	case strings.Contains(message, "destinatario no existe"):
		fmt.Println("Verifica el nombre del destinatario antes de volver a enviar.")
	case strings.Contains(message, "usuario ya existe"):
		fmt.Println("Prueba con otro nombre de usuario. Cada empleado necesita uno distinto.")
	case strings.Contains(message, "usuario inválido"):
		fmt.Println("Usa un nombre corto, sin espacios, y una contraseña de al menos 12 caracteres.")
	case strings.Contains(message, "las contraseñas no coinciden"):
		fmt.Println("Escríbelas nuevamente. Recuerda que al escribirlas no se verán caracteres.")
	case strings.Contains(message, "solo un administrador"):
		fmt.Println("Solicita ayuda a la persona responsable de administrar las cuentas.")
	default:
		fmt.Println("Revisa los datos y vuelve a intentarlo. Si persiste, consulta al administrador.")
	}
}

func (ui *ConsoleUI) askPassword(label string) (string, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return "", fmt.Errorf("para proteger la contraseña, ejecuta el cliente desde la pestaña Terminal de GoLand")
	}
	fmt.Print(label)
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	return string(password), err
}

func (ui *ConsoleUI) ShowMenu() {
	fmt.Printf("\n=== CORREOS INTERNOS | %s ===\n", ui.client.username)
	fmt.Println("1. Bandeja de entrada")
	fmt.Println("2. Mensajes enviados")
	fmt.Println("3. Redactar y enviar")
	fmt.Println("4. Leer mensaje")
	fmt.Println("5. Eliminar mensaje")
	fmt.Println("6. Cerrar sesión")
	if ui.client.role == "admin" {
		fmt.Println("7. Administrar usuarios")
	}
}

func wantsCancel(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "cancelar")
}

func validAccountName(username string) bool {
	if len(username) < 1 || len(username) > 32 {
		return false
	}
	for _, letter := range username {
		if !(letter >= 'a' && letter <= 'z' || letter >= '0' && letter <= '9' || letter == '_' || letter == '-' || letter == '.') {
			return false
		}
	}
	return true
}

func (ui *ConsoleUI) registerEmployee() error {
	fmt.Println("\n=== REGISTRAR NUEVO EMPLEADO ===")
	fmt.Println("Puedes escribir 'cancelar' para volver al menú de administración.")
	for ui.client.token != "" {
		username, err := ui.ask("Nombre del nuevo usuario: ")
		if err != nil {
			return err
		}
		if wantsCancel(username) {
			fmt.Println("Registro cancelado.")
			return nil
		}
		username = strings.ToLower(strings.TrimSpace(username))
		if !validAccountName(username) {
			fmt.Println("[AVISO] Escribe un nombre de 1 a 32 caracteres, sin espacios ni símbolos especiales.")
			continue
		}
		users, err := ui.client.FetchUsers()
		if err != nil {
			ui.ShowError(err)
			continue
		}
		exists := false
		for _, person := range users {
			if person.Username == username {
				exists = true
				break
			}
		}
		if exists {
			fmt.Printf("[AVISO] El usuario '%s' ya está registrado. Elige otro nombre.\n", username)
			continue
		}
		fmt.Println("¡Nombre disponible!")
		for ui.client.token != "" {
			password, err := ui.askPassword("Contraseña (mínimo 12 caracteres, o 'cancelar'): ")
			if err != nil {
				return err
			}
			if wantsCancel(password) {
				fmt.Println("Registro cancelado.")
				return nil
			}
			if len(password) < 12 || len(password) > 128 {
				fmt.Println("[AVISO] La contraseña debe tener entre 12 y 128 caracteres. Inténtalo nuevamente.")
				continue
			}
			confirm, err := ui.askPassword("Repite la contraseña (o 'cancelar'): ")
			if err != nil {
				return err
			}
			if wantsCancel(confirm) {
				fmt.Println("Registro cancelado.")
				return nil
			}
			if password != confirm {
				fmt.Println("[ERROR] Las contraseñas no coinciden. Vamos a intentarlo nuevamente.")
				continue
			}
			if err := ui.client.RegisterUser(username, password); err != nil {
				ui.ShowError(err)
				fmt.Println("Puedes probar otro nombre de usuario o escribir 'cancelar'.")
				break
			}
			fmt.Printf("¡Listo! La cuenta de %s fue creada. Ya puede iniciar sesión.\n", username)
			return nil
		}
	}
	return nil
}

func (ui *ConsoleUI) composeMessage() error {
	fmt.Println("\n=== REDACTAR MENSAJE ===")
	fmt.Println("Puedes escribir 'cancelar' para regresar al menú de correos.")
	for ui.client.token != "" {
		receiver, err := ui.ask("Destinatario: ")
		if err != nil {
			return err
		}
		if wantsCancel(receiver) {
			fmt.Println("Redacción cancelada.")
			return nil
		}
		receiver = strings.ToLower(strings.TrimSpace(receiver))
		if !validAccountName(receiver) {
			fmt.Println("[AVISO] Escribe un destinatario válido, sin espacios ni símbolos especiales.")
			continue
		}
		exists, err := ui.client.RecipientExists(receiver)
		if err != nil {
			ui.ShowError(err)
			continue
		}
		if !exists {
			fmt.Printf("[ERROR] No encontramos al destinatario '%s'. Comprueba el nombre e inténtalo nuevamente.\n", receiver)
			continue
		}
		fmt.Println("¡Destinatario encontrado!")
		var subject string
		for {
			subject, err = ui.ask("Asunto (o 'cancelar'): ")
			if err != nil {
				return err
			}
			if wantsCancel(subject) {
				fmt.Println("Redacción cancelada.")
				return nil
			}
			if len(strings.TrimSpace(subject)) > 0 && len(subject) <= 150 {
				break
			}
			fmt.Println("[ERROR] El asunto no puede estar vacío ni superar 150 caracteres. Escríbelo nuevamente.")
		}
		var body string
		for {
			body, err = ui.ask("Texto del mensaje (una línea, o 'cancelar'): ")
			if err != nil {
				return err
			}
			if wantsCancel(body) {
				fmt.Println("Redacción cancelada.")
				return nil
			}
			if len(strings.TrimSpace(body)) > 0 && len(body) <= 10000 {
				break
			}
			fmt.Println("[ERROR] El mensaje no puede estar vacío ni superar 10000 caracteres. Escríbelo nuevamente.\"")
		}
		if err := ui.client.SendMessage(modelos.SendRequest{Receiver: receiver, Subject: subject, Body: body}); err != nil {
			ui.ShowError(err)
			fmt.Println("El mensaje no se envió. Puedes intentar redactarlo de nuevo o cancelar.")
			continue
		}
		fmt.Println("¡Mensaje enviado! Puedes verlo en la bandeja de enviados (opción 2).")
		return nil
	}
	return nil
}

func (ui *ConsoleUI) adminMenu() error {
	for ui.client.token != "" {
		fmt.Println("\n=== ADMINISTRACIÓN DE USUARIOS ===")
		fmt.Println("1. Registrar nuevo empleado")
		fmt.Println("2. Consultar usuarios registrados")
		fmt.Println("3. Consultar actividad y métricas")
		fmt.Println("4. Volver al correo")
		option, err := ui.ask("Elige una opción: ")
		if err != nil {
			return err
		}
		switch option {
		case "1":
			if err := ui.registerEmployee(); err != nil {
				return err
			}
		case "2":
			users, err := ui.client.FetchUsers()
			if err != nil {
				ui.ShowError(err)
				continue
			}
			fmt.Println("\nUSUARIOS REGISTRADOS")
			for _, person := range users {
				fmt.Printf("- %-20s | %s\n", person.Username, person.Role)
			}
		case "3":
			report, err := ui.client.FetchAudit()
			if err != nil {
				ui.ShowError(err)
				continue
			}
			stats := report.Metrics
			fmt.Printf("\nACTIVIDAD: %d operaciones (%d correctas, %d fallidas)\n", stats.Total, stats.Successful, stats.Failed)
			fmt.Printf("Tiempo promedio: %d ms | P95: %d ms\n", stats.AverageMS, stats.P95MS)
			start := len(report.Events) - 15
			if start < 0 {
				start = 0
			}
			for _, entry := range report.Events[start:] {
				fmt.Printf("%s | %-12s | %-15s | %-25s | HTTP %d | %d ms\n",
					entry.Date.Local().Format("02/01 15:04"), entry.Username, entry.Origin,
					entry.Action, entry.StatusCode, entry.DurationMS)
			}
		case "4":
			return nil
		default:
			fmt.Println("Selecciona 1, 2, 3 o 4 para continuar.")
		}
	}
	return nil
}

func (ui *ConsoleUI) showStartMenu() {
	fmt.Println("\n=== MENÚ PRINCIPAL ===")
	fmt.Println("1. Iniciar sesión")
	fmt.Println("2. ¿Cómo obtener una cuenta?")
	fmt.Println("3. Ayuda")
	fmt.Println("0. Salir")
}

func (ui *ConsoleUI) showAccountInfo() {
	fmt.Println("\n=== ¿CÓMO OBTENER UNA CUENTA? ===")
	fmt.Println("Este sistema es exclusivo para empleados autorizados de la empresa.")
	fmt.Println("Solicita tu usuario y una contraseña al administrador de sistemas.")
	fmt.Println("Por seguridad, los empleados no pueden crear cuentas por su cuenta.")
	fmt.Println("El administrador puede registrar empleados después de iniciar sesión.")
}

func (ui *ConsoleUI) showHelp() {
	fmt.Println("\n=== AYUDA ===")
	fmt.Println("1. Si ya tienes una cuenta, selecciona Iniciar sesión.")
	fmt.Println("2. Escribe tus credenciales. Tu contraseña no aparecerá en pantalla.")
	fmt.Println("3. Después puedes consultar bandejas, enviar, leer y eliminar mensajes.")
	fmt.Println("4. Para leer o eliminar un mensaje, usa el ID de tu bandeja.")
	fmt.Println("5. Si no tienes cuenta o olvidaste tu contraseña, contacta al administrador.")
	fmt.Println("No necesitas tener una cuenta para consultar esta ayuda.")
}

func (ui *ConsoleUI) login() error {
	if err := ui.client.Connect(); err != nil {
		ui.ShowError(err)
		return nil
	}
	for ui.client.token == "" {
		fmt.Println("\n=== INICIAR SESIÓN ===")
		user, err := ui.ask("Usuario (o 'volver' para regresar): ")
		if err != nil {
			return err
		}
		if strings.EqualFold(user, "volver") {
			return nil
		}
		if !validAccountName(strings.ToLower(strings.TrimSpace(user))) {
			fmt.Println("[AVISO] Revisa el nombre de usuario: usa entre 1 y 32 caracteres, sin espacios.")
			continue
		}
		pass, err := ui.askPassword("Contraseña (no se mostrará): ")
		if err != nil {
			ui.ShowError(err)
			return err
		}
		if err := ui.client.Login(user, pass); err != nil {
			ui.ShowError(err)
			fmt.Println("Puedes intentarlo de nuevo o escribir 'volver' para regresar al inicio.")
			continue
		}
		fmt.Printf("¡Bienvenido, %s! Iniciaste sesión correctamente.\n", ui.client.username)
		if ui.client.role == "admin" {
			fmt.Println("Tu cuenta es administradora. La opción 7 te permite gestionar empleados.")
		}
		messages, err := ui.client.FetchInbox()
		if err != nil {
			ui.ShowError(err)
		} else {
			ui.mailbox.DisplayInbox(messages)
		}
	}
	return nil
}

// Run coordina todas las operaciones principales del menú.
func (ui *ConsoleUI) Run() error {
	fmt.Println("=== BIENVENIDO AL SISTEMA DE CORREOS INTERNOS ===")
	fmt.Println("Puedes usar todas las opciones escribiendo su número y presionando Enter.")
	for {
		if ui.client.token == "" {
			ui.showStartMenu()
			option, err := ui.ask("Selecciona una opción: ")
			if err != nil {
				return err
			}
			switch option {
			case "1":
				if err := ui.login(); err != nil {
					return err
				}
			case "2":
				ui.showAccountInfo()
			case "3":
				ui.showHelp()
			case "0", "salir":
				fmt.Println("¡Hasta pronto!")
				return nil
			default:
				fmt.Println("Selecciona 0, 1, 2 o 3 para continuar.")
			}
			continue
		}
		ui.ShowMenu()
		option, err := ui.ask("¿Qué deseas hacer? Opción: ")
		if err != nil {
			return err
		}
		switch option {
		case "1":
			msgs, err := ui.client.FetchInbox()
			if err != nil {
				ui.ShowError(err)
			} else {
				ui.mailbox.DisplayInbox(msgs)
			}
		case "2":
			msgs, err := ui.client.FetchSent()
			if err != nil {
				ui.ShowError(err)
			} else {
				ui.mailbox.DisplaySent(msgs)
			}
		case "3":
			if err := ui.composeMessage(); err != nil {
				return err
			}
		case "4":
			id, err := ui.ask("ID del mensaje: ")
			if err != nil {
				return err
			}
			msg, err := ui.client.ReadMessage(id)
			if err != nil {
				ui.ShowError(err)
			} else {
				fmt.Printf("\nDe: %s\nPara: %s\nAsunto: %s\nFecha: %s\n\n%s\n", msg.Sender, msg.Receiver, msg.Subject, msg.Timestamp.Local().Format("02/01/2006 15:04"), msg.Body)
			}
		case "5":
			id, err := ui.ask("ID del mensaje: ")
			if err != nil {
				return err
			}
			confirm, err := ui.ask("¿Eliminar de tu bandeja? (s/n): ")
			if err != nil {
				return err
			}
			if strings.EqualFold(confirm, "s") {
				if err := ui.client.DeleteMessage(id); err != nil {
					ui.ShowError(err)
				} else {
					fmt.Println("Mensaje eliminado de tu bandeja. El correo de la otra persona no se ha borrado.")
				}
			} else {
				fmt.Println("Operación cancelada: el mensaje sigue en tu bandeja.")
			}
		case "6":
			if err := ui.client.Logout(); err != nil {
				fmt.Println("Sesión cerrada en este equipo, pero no se pudo confirmar la revocación en el servidor:", err)
			} else {
				fmt.Println("Sesión cerrada. ¡Hasta pronto!")
			}
		case "7":
			if ui.client.role != "admin" {
				fmt.Println("Esta opción solo está disponible para administradores.")
				continue
			}
			if err := ui.adminMenu(); err != nil {
				return err
			}
		default:
			fmt.Println("Elige una opción del 1 al 6, o 7 si eres administrador.")
		}
	}
}
