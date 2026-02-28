package logger

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

type Entry struct {
	Timestamp  string `json:"timestamp"`
	Level      string `json:"level"`
	Service    string `json:"service_name"`
	TraceID    string `json:"trace_id,omitempty"`
	Method     string `json:"method,omitempty"`
	Path       string `json:"path,omitempty"`
	Status     int    `json:"status,omitempty"`
	DurationMs int    `json:"duration_ms,omitempty"`
	ClientIP   string `json:"client_ip,omitempty"`
	Message    string `json:"message"`
}

type Logger struct {
	service string
	out     *log.Logger
	file    *os.File
}

func New(service, logDir string) (*Logger, error) {
	os.MkdirAll(logDir, os.ModePerm)
	path := fmt.Sprintf("%s/%s.log", logDir, service)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}
	return &Logger{
		service: service,
		out:     log.New(f, "", 0),
		file:    f,
	}, nil
}

func (l *Logger) Close() { l.file.Close() }

func (l *Logger) Log(e Entry) {
	e.Timestamp = time.Now().Format(time.RFC3339Nano)
	e.Service = l.service
	data, _ := json.Marshal(e)
	l.out.Println(string(data))
}

func (l *Logger) Info(msg string) {
	l.Log(Entry{Level: "INFO", Message: msg})
}

func (l *Logger) Error(msg string) {
	l.Log(Entry{Level: "ERROR", Message: msg})
}

func (l *Logger) Warn(msg string) {
	l.Log(Entry{Level: "WARN", Message: msg})
}

// Middleware 是通用的 HTTP 日志中间件
func (l *Logger) Middleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: 200}
		next(rec, r)
		l.Log(Entry{
			Level:      levelFromStatus(rec.status),
			Method:     r.Method,
			Path:       r.URL.Path,
			Status:     rec.status,
			DurationMs: int(time.Since(start).Milliseconds()),
			ClientIP:   r.RemoteAddr,
			TraceID:    r.Header.Get("X-Trace-ID"),
			Message:    fmt.Sprintf("%s %s → %d", r.Method, r.URL.Path, rec.status),
		})
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func levelFromStatus(code int) string {
	if code >= 500 {
		return "ERROR"
	}
	if code >= 400 {
		return "WARN"
	}
	return "INFO"
}
