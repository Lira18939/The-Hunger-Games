package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	_ "modernc.org/sqlite"

	"expense-tracker/internal/handlers"
	"expense-tracker/internal/repository"
)

func main() {
	// 1. Подключаем БД
	db, err := sql.Open("sqlite", "expenses.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// 2. Применяем миграции
	applyMigrations(db)

	// 3. Инициализируем репозитории
	expensesRepo := repository.NewExpenseRepository(db)
	usersRepo := repository.NewUserRepository(db)
	sessionsRepo := repository.NewSessionRepository(db)

	// 4. Создаем обработчик (Handler)
	h := handlers.NewHandler(expensesRepo, usersRepo, sessionsRepo)

	// 5. Настраиваем маршруты
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/expenses", http.StatusSeeOther)
	})

	// Публичные маршруты (без авторизации)
	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet { h.LoginPage(w, r) } else { h.Login(w, r) }
	})
	http.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet { h.RegisterPage(w, r) } else { h.Register(w, r) }
	})
	http.HandleFunc("/logout", h.Logout)

	// Защищенные маршруты (оборачиваем в AuthMiddleware)
	http.HandleFunc("/expenses", h.AuthMiddleware(h.ListExpenses))
	http.HandleFunc("/add", h.AuthMiddleware(h.ShowAddForm))
	http.HandleFunc("/create", h.AuthMiddleware(h.CreateExpense))
	http.HandleFunc("/edit", h.AuthMiddleware(h.ShowEditForm))
	http.HandleFunc("/update", h.AuthMiddleware(h.UpdateExpense))
	http.HandleFunc("/delete", h.AuthMiddleware(h.DeleteExpense))

	// --- НОВЫЕ МАРШРУТЫ ДЛЯ 6 ЭТАПА (СТАТИСТИКА) ---
	http.HandleFunc("/stats", h.AuthMiddleware(h.StatsPage))
	http.HandleFunc("/api/stats/by-category", h.AuthMiddleware(h.ApiStatsByCategory))
	http.HandleFunc("/api/stats/by-month", h.AuthMiddleware(h.ApiStatsByMonth))

	// 6. Статика (css)
	fs := http.FileServer(http.Dir("./web/static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	log.Println("Сервер запущен на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// Простая функция для применения всех SQL файлов из папки migrations
func applyMigrations(db *sql.DB) {
	files, err := os.ReadDir("migrations")
	if err != nil {
		log.Fatal(err)
	}

	for _, f := range files {
		if !f.IsDir() {
			content, _ := os.ReadFile("migrations/" + f.Name())
			_, err := db.Exec(string(content))
			if err != nil {
				log.Printf("Ошибка миграции %s: %v", f.Name(), err)
			}
		}
	}
}