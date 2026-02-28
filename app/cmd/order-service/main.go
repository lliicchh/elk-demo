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

type Order struct {
	ID        int       `json:"id"`
	UserID    string    `json:"user_id"`
	Product   string    `json:"product"`
	Amount    float64   `json:"amount"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

var (
	orders  []Order
	mu      sync.RWMutex
	counter int
)

var products = []struct {
	Name  string
	Price float64
}{
	{"iPhone 16", 7999},
	{"MacBook Pro", 14999},
	{"AirPods Pro", 1799},
	{"iPad Air", 4799},
	{"Apple Watch", 2999},
}

func main() {
	l, err := logger.New("order-service", "/logs")
	if err != nil {
		panic(err)
	}
	defer l.Close()

	http.HandleFunc("/order/create", l.Middleware(createHandler))
	http.HandleFunc("/order/list", l.Middleware(listHandler))
	http.HandleFunc("/order/cancel", l.Middleware(cancelHandler))
	http.HandleFunc("/health", healthHandler)

	addr := ":8082"
	l.Info(fmt.Sprintf("order-service starting on %s", addr))
	fmt.Printf("[order-service] listening on %s\n", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		l.Error(err.Error())
	}
}

func createHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "user_id required"})
		return
	}

	// 模拟库存检查 + 下单延迟
	time.Sleep(time.Duration(rand.Intn(100)+20) * time.Millisecond)

	// 10% 概率模拟库存不足
	if rand.Intn(10) == 0 {
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]string{"error": "out of stock"})
		return
	}

	p := products[rand.Intn(len(products))]
	qty := rand.Intn(3) + 1

	mu.Lock()
	counter++
	order := Order{
		ID:        counter,
		UserID:    userID,
		Product:   p.Name,
		Amount:    p.Price * float64(qty),
		Status:    "created",
		CreatedAt: time.Now(),
	}
	orders = append(orders, order)
	mu.Unlock()

	json.NewEncoder(w).Encode(order)
}

func listHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")

	mu.RLock()
	var result []Order
	for _, o := range orders {
		if userID == "" || o.UserID == userID {
			result = append(result, o)
		}
	}
	mu.RUnlock()

	// 模拟数据库查询延迟
	time.Sleep(time.Duration(rand.Intn(30)+5) * time.Millisecond)

	if result == nil {
		result = []Order{}
	}
	json.NewEncoder(w).Encode(map[string]interface{}{
		"total":  len(result),
		"orders": result,
	})
}

func cancelHandler(w http.ResponseWriter, r *http.Request) {
	orderID := r.URL.Query().Get("order_id")
	if orderID == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "order_id required"})
		return
	}

	// 模拟退款处理延迟
	time.Sleep(time.Duration(rand.Intn(80)+30) * time.Millisecond)

	mu.Lock()
	found := false
	for i := range orders {
		if fmt.Sprintf("%d", orders[i].ID) == orderID {
			if orders[i].Status == "cancelled" {
				mu.Unlock()
				w.WriteHeader(http.StatusConflict)
				json.NewEncoder(w).Encode(map[string]string{"error": "order already cancelled"})
				return
			}
			orders[i].Status = "cancelled"
			found = true
			break
		}
	}
	mu.Unlock()

	if !found {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "order not found"})
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "order cancelled", "order_id": orderID})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
}
