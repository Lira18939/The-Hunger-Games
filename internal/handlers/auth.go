package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func contextWithUserID(ctx context.Context, userID int) context.Context {
	return context.WithValue(ctx, UserIDKey, userID)
}


// --- РЕГИСТРАЦИЯ ---

func (h *Handler) RegisterPage(w http.ResponseWriter, r *http.Request) {
	templates.ExecuteTemplate(w, "register.html", nil)
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	email := strings.TrimSpace(strings.ToLower(r.FormValue("email")))
	password := r.FormValue("password")

	if email == "" || len(password) < 6 {
		http.Error(w, "Email пустой или пароль короче 6 символов", http.StatusBadRequest)
		return
	}

	// Хэшируем пароль
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}

	_, err = h.Users.Create(r.Context(), email, string(hash))
	if err != nil {
		http.Error(w, "Ошибка регистрации (возможно, email занят)", http.StatusBadRequest)
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// --- ВХОД ---

func (h *Handler) LoginPage(w http.ResponseWriter, r *http.Request) {
	templates.ExecuteTemplate(w, "login.html", nil)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	email := strings.TrimSpace(strings.ToLower(r.FormValue("email")))
	password := r.FormValue("password")

	// Ищем пользователя
	user, err := h.Users.GetByEmail(r.Context(), email)
	if err != nil {
		http.Error(w, "Неверный email или пароль", http.StatusUnauthorized)
		return
	}

	// Сравниваем пароль с хэшем
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		http.Error(w, "Неверный email или пароль", http.StatusUnauthorized)
		return
	}

	// Создаем сессию (генерируем случайную строку)
	b := make([]byte, 32)
	rand.Read(b)
	sessionID := hex.EncodeToString(b)
	expiresAt := time.Now().Add(7 * 24 * time.Hour) // Сессия живет 7 дней

	err = h.Sessions.Create(r.Context(), sessionID, user.ID, expiresAt)
	if err != nil {
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}

	// Ставим куки
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
	})
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

// --- ВЫХОД ---

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		h.Sessions.Delete(r.Context(), cookie.Value) // Удаляем из БД
	}
	// Очищаем куки в браузере
	http.SetCookie(w, &http.Cookie{Name: "session_id", Value: "", Path: "/", MaxAge: -1})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}