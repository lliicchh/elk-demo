package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"time"

	"elk-demo/pkg/logger"
)

var (
	users   = map[string]string{} // username -> password
	mu      sync.RWMutex
	counter int
)

func main() {
	l, err := logger.New("user-service", "/logs")
	if err != nil {
		panic(err)
	}
	defer l.Close()

	http.HandleFunc("/user/register", l.Middleware(registerHandler))
	http.HandleFunc("/user/login", l.Middleware(loginHandler))
	http.HandleFunc("/user/profile", l.Middleware(profileHandler))
	http.HandleFunc("/health", healthHandler)

	addr := ":8081"
	l.Info(fmt.Sprintf("user-service starting on %s", addr))
	fmt.Printf("[user-service] listening on %s\n", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		l.Error(err.Error())
	}
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	username := r.URL.Query().Get("username")
	password := r.URL.Query().Get("password")
	if username == "" || password == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "username and password required"})
		return
	}

	mu.Lock()
	if _, exists := users[username]; exists {
		mu.Unlock()
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]string{"error": "user already exists"})
		return
	}
	counter++
	users[username] = password
	mu.Unlock()

	// 模拟数据库写入延迟
	time.Sleep(time.Duration(rand.Intn(50)+10) * time.Millisecond)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"user_id":  counter,
		"username": username,
		"message":  "registered successfully",
	})
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	username := r.URL.Query().Get("username")
	password := r.URL.Query().Get("password")

	mu.RLock()
	stored, exists := users[username]
	mu.RUnlock()

	// 模拟认证延迟
	time.Sleep(time.Duration(rand.Intn(30)+5) * time.Millisecond)

	if !exists || stored != password {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid credentials"})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"username": username,
		"token":    fmt.Sprintf("tok_%d", time.Now().UnixNano()),
		"message":  "login successful",
	})
}

func profileHandler(w http.ResponseWriter, r *http.Request) {
	username := r.URL.Query().Get("username")

	mu.RLock()
	_, exists := users[username]
	mu.RUnlock()

	if !exists {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "user not found"})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"username":   username,
		"created_at": time.Now().Add(-24 * time.Hour).Format(time.RFC3339),
	})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
}
