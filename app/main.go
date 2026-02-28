package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"time"
)

// LogEntry 结构化日志
type LogEntry struct {
	Timestamp string `json:"timestamp"`
	Level     string `json:"level"`
	Method    string `json:"method"`
	Path      string `json:"path"`
	Status    int    `json:"status"`
	Duration  int    `json:"duration_ms"`
	ClientIP  string `json:"client_ip"`
	Message   string `json:"message"`
}

var logger *log.Logger

func writeLog(entry LogEntry) {
	data, _ := json.Marshal(entry)
	logger.Println(string(data))
}

func logMiddleware(next http.HandlerFunc, handler string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next(w, r)
		duration := time.Since(start).Milliseconds()

		writeLog(LogEntry{
			Timestamp: time.Now().Format(time.RFC3339),
			Level:     "INFO",
			Method:    r.Method,
			Path:      r.URL.Path,
			Status:    http.StatusOK,
			Duration:  int(duration),
			ClientIP:  r.RemoteAddr,
			Message:   fmt.Sprintf("handled by %s", handler),
		})
	}
}

// GET /hello — 简单问候
func helloHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("hello elk!\n"))
}

// GET /time — 返回当前时间
func timeHandler(w http.ResponseWriter, r *http.Request) {
	now := time.Now().Format(time.RFC3339)
	fmt.Fprintf(w, "current time: %s\n", now)
}

// GET /random — 返回随机数，偶尔模拟慢请求
func randomHandler(w http.ResponseWriter, r *http.Request) {
	// 模拟随机延迟 0~200ms
	delay := rand.Intn(200)
	time.Sleep(time.Duration(delay) * time.Millisecond)

	n := rand.Intn(1000)
	fmt.Fprintf(w, "random number: %d (took %dms)\n", n, delay)
}

// GET /error — 模拟错误日志
func errorHandler(w http.ResponseWriter, r *http.Request) {
	writeLog(LogEntry{
		Timestamp: time.Now().Format(time.RFC3339),
		Level:     "ERROR",
		Method:    r.Method,
		Path:      r.URL.Path,
		Status:    http.StatusInternalServerError,
		Duration:  0,
		ClientIP:  r.RemoteAddr,
		Message:   "simulated internal server error",
	})
	http.Error(w, "internal server error", http.StatusInternalServerError)
}

func main() {
	// 确保 logs 目录存在
	os.MkdirAll("../logs", os.ModePerm)

	file, err := os.OpenFile("../logs/app.log",
		os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	logger = log.New(file, "", 0) // 不加前缀，日志本身是 JSON

	http.HandleFunc("/hello", logMiddleware(helloHandler, "hello"))
	http.HandleFunc("/time", logMiddleware(timeHandler, "time"))
	http.HandleFunc("/random", logMiddleware(randomHandler, "random"))
	http.HandleFunc("/error", errorHandler)

	addr := ":8081"
	writeLog(LogEntry{
		Timestamp: time.Now().Format(time.RFC3339),
		Level:     "INFO",
		Method:    "",
		Path:      "",
		Status:    0,
		Duration:  0,
		ClientIP:  "",
		Message:   fmt.Sprintf("server starting on %s", addr),
	})

	fmt.Printf("HTTP server listening on %s\n", addr)
	fmt.Println("Endpoints: /hello, /time, /random, /error")
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}
