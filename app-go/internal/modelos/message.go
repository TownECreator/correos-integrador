package modelos

import "time"

// Message representa un correo interno; no se utiliza SMTP externo.
type Message struct {
	ID                string    `json:"id"`
	Sender            string    `json:"sender"`
	Receiver          string    `json:"receiver"`
	Subject           string    `json:"subject"`
	Body              string    `json:"body"`
	Timestamp         time.Time `json:"timestamp"`
	Read              bool      `json:"read"`
	DeletedBySender   bool      `json:"deleted_by_sender,omitempty"`
	DeletedByReceiver bool      `json:"deleted_by_receiver,omitempty"`
}

// SendRequest no acepta el remitente del cliente: se obtiene de su sesión.
type SendRequest struct {
	Receiver string `json:"receiver"`
	Subject  string `json:"subject"`
	Body     string `json:"body"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token    string `json:"token"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

type UserInfo struct {
	Username string `json:"username"`
	Role     string `json:"role"`
}

type LogEntry struct {
	Date       time.Time `json:"date"`
	Username   string    `json:"username"`
	Origin     string    `json:"origin"`
	Action     string    `json:"action"`
	Result     string    `json:"result"`
	StatusCode int       `json:"status_code"`
	DurationMS int64     `json:"duration_ms"`
}

type LogMetrics struct {
	Total       int   `json:"total"`
	Successful  int   `json:"successful"`
	Failed      int   `json:"failed"`
	AverageMS   int64 `json:"average_ms"`
	P95MS       int64 `json:"p95_ms"`
}

type AuditReport struct {
	Events  []LogEntry `json:"events"`
	Metrics LogMetrics `json:"metrics"`
}
