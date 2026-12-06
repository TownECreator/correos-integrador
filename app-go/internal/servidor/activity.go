package servidor

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"correos-integrador/app-go/internal/modelos"
)

type ActivityLog struct {
	mu      sync.Mutex
	logPath string
}

func NewActivityLog(path string) *ActivityLog { return &ActivityLog{logPath: path} }

func (a *ActivityLog) Record(entry modelos.LogEntry) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(a.logPath), 0700); err != nil { return err }
	f, err := os.OpenFile(a.logPath, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0600)
	if err != nil { return err }
	defer f.Close()
	return json.NewEncoder(f).Encode(entry)
}

// Report devuelve como máximo los últimos 100 eventos y métricas del registro.
// La lectura solo se ofrece por rutas administrativas autenticadas.
func (a *ActivityLog) Report() (modelos.AuditReport, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	report := modelos.AuditReport{Events: []modelos.LogEntry{}}
	f, err := os.Open(a.logPath)
	if errors.Is(err, os.ErrNotExist) { return report, nil }
	if err != nil { return report, err }
	defer f.Close()
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 4096), 1<<20)
	var durations []int64
	var sum int64
	for scanner.Scan() {
		var entry modelos.LogEntry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil { return report, err }
		report.Metrics.Total++
		if entry.Result == "ok" { report.Metrics.Successful++ } else { report.Metrics.Failed++ }
		durations = append(durations, entry.DurationMS)
		sum += entry.DurationMS
		report.Events = append(report.Events, entry)
		if len(report.Events) > 100 { report.Events = report.Events[1:] }
	}
	if err := scanner.Err(); err != nil { return report, err }
	if len(durations) > 0 {
		report.Metrics.AverageMS = sum / int64(len(durations))
		sort.Slice(durations, func(i, j int) bool { return durations[i] < durations[j] })
		index := (95*len(durations)+99)/100 - 1
		report.Metrics.P95MS = durations[index]
	}
	return report, nil
}
