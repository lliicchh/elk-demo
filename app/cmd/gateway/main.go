package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"elk-demo/pkg/logger"
)

func main() {
	l, err := logger.New("gateway", "/logs")
	if err != nil {
		panic(err)
	}
	defer l.Close()

	http.HandleFunc("/hello", l.Middleware(helloHandler))
	http.HandleFunc("/time", l.Middleware(timeHandler))
	http.HandleFunc("/random", l.Middleware(randomHandler))
	http.HandleFunc("/error", l.Middleware(errorHandler))
	http.HandleFunc("/health", healthHandler)

	addr := ":8080"
	l.Info(fmt.Sprintf("gateway starting on %s", addr))
	fmt.Printf("[gateway] listening on %s\n", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		l.Error(err.Error())
	}
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]string{"message": "hello from gateway"})
}

func timeHandler(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]string{"time": time.Now().Format(time.RFC3339)})
}

func randomHandler(w http.ResponseWriter, r *http.Request) {
	delay := rand.Intn(200)
	time.Sleep(time.Duration(delay) * time.Millisecond)
	json.NewEncoder(w).Encode(map[string]int{"number": rand.Intn(1000), "delay_ms": delay})
}

func errorHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(map[string]string{"error": "simulated gateway error"})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
}
