package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	_ "modernc.org/sqlite"

	"expense-tracker/internal/handlers"
	"expense-tracker/internal/repository"
)

func main() {
	// Загружаем переменные из .env файла
	err := godotenv.Load()
	if err != nil {
		log.Println("Файл .env не найден, используем настройки по умолчанию")
	}

	// Читаем настройки
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // Значение по умолчанию, если .env пуст
	}
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "expenses.db"
	}

	// 1. Подключаем БД
	db, err := sql.Open("sqlite", dbPath)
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

	// 5. Создаем собственный мультиплексор (маршрутизатор)
	mux := http.NewServeMux()

	// Публичные маршруты (без авторизации)
	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			h.LoginPage(w, r)
		} else {
			h.Login(w, r)
		}
	})
	mux.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			h.RegisterPage(w, r)
		} else {
			h.Register(w, r)
		}
	})
	mux.HandleFunc("/logout", h.Logout)

	// Защищенные маршруты (оборачиваем в AuthMiddleware)
	mux.HandleFunc("/expenses", h.AuthMiddleware(h.ListExpenses))
	mux.HandleFunc("/add", h.AuthMiddleware(h.ShowAddForm))
	mux.HandleFunc("/create", h.AuthMiddleware(h.CreateExpense))
	mux.HandleFunc("/edit", h.AuthMiddleware(h.ShowEditForm))
	mux.HandleFunc("/update", h.AuthMiddleware(h.UpdateExpense))
	mux.HandleFunc("/delete", h.AuthMiddleware(h.DeleteExpense))
	mux.HandleFunc("/export", h.AuthMiddleware(h.ExportCSV))

	// Маршруты для статистики
	mux.HandleFunc("/stats", h.AuthMiddleware(h.StatsPage))
	mux.HandleFunc("/api/stats/by-category", h.AuthMiddleware(h.ApiStatsByCategory))
	mux.HandleFunc("/api/stats/by-month", h.AuthMiddleware(h.ApiStatsByMonth))

	// Статика (css, js, картинки)
	fs := http.FileServer(http.Dir("./web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Обработка корня
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			w.WriteHeader(http.StatusNotFound)
			handlers.RenderError(w, "404.html")
			return
		}
		http.Redirect(w, r, "/expenses", http.StatusSeeOther)
	})

	// Middleware
	handler := handlers.LoggingMiddleware(h.RecoveryMiddleware(mux))

	log.Printf("Сервер запущен на http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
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