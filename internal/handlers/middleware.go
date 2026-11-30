package handlers

import (
	"log"
	"net/http"
	"time"
)

// AuthMiddleware проверяет, есть ли у пользователя валидная сессия.
func (h *Handler) AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_id")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		session, err := h.Sessions.Get(r.Context(), cookie.Value)
		if err != nil || session.ExpiresAt.Before(time.Now()) {
			http.SetCookie(w, &http.Cookie{Name: "session_id", Value: "", Path: "/", MaxAge: -1})
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		ctx := r.Context()
		ctx = contextWithUserID(ctx, int(session.UserID))
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

// statusRecorder нужен, чтобы узнать, какой код ответа (200, 404 и т.д.) вернул сервер
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// LoggingMiddleware логирует каждый запрос: метод, путь, статус и время
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		
		next.ServeHTTP(rec, r)
		
		duration := time.Since(start)
		log.Printf("%s %s | Статус: %d | Время: %v", r.Method, r.URL.Path, rec.status, duration)
	})
}

// RecoveryMiddleware перехватывает паники (ошибки), чтобы сервер не падал
func (h *Handler) RecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("ПАНИКА: %v", err)
				w.WriteHeader(http.StatusInternalServerError)
				// Рендерим красивую страницу 500
				templates.ExecuteTemplate(w, "500.html", nil)
			}
		}()
		next.ServeHTTP(w, r)
	})
}