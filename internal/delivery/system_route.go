package delivery

import (
	"net/http"
	"time"
)

// Endpoint sistem: info API root dan health check.
// Fungsi serveXxx adalah titik masuk delivery yang memanggil usecase (tanpa controller/handler).

func (rt *Router) serveRoot(w http.ResponseWriter, r *http.Request) {
	SendJSON(w, http.StatusOK, "CleanNest Backend Laundry API", map[string]interface{}{
		"status":       "online",
		"version":      "1.0.0",
		"architecture": "Clean Architecture (No Controller/Handler)",
		"endpoints": map[string]string{
			"health":   "GET /api/v1/health",
			"services": "GET /api/v1/services",
			"track":    "GET /api/v1/orders/track?code={order_code}",
			"login":    "POST /api/v1/auth/login",
			"register": "POST /api/v1/auth/register",
		},
	})
}

func (rt *Router) serveHealthCheck(w http.ResponseWriter, r *http.Request) {
	SendJSON(w, http.StatusOK, "CleanNest Backend Laundry API running smoothly", map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now(),
		"version":   "1.0.0",
	})
}
