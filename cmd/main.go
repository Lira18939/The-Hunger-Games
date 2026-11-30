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

	// Маршруты для 6 этапа (Статистика)
	mux.HandleFunc("/stats", h.AuthMiddleware(h.StatsPage))
	mux.HandleFunc("/api/stats/by-category", h.AuthMiddleware(h.ApiStatsByCategory))
	mux.HandleFunc("/api/stats/by-month", h.AuthMiddleware(h.ApiStatsByMonth))

	// Статика (css, js, картинки)
	fs := http.FileServer(http.Dir("./web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Обработка корня (перенаправление) и кастомная 404 страница (7 этап)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			// Если путь не корневой и не совпал с другими маршрутами — отдаем 404
			w.WriteHeader(http.StatusNotFound)
			handlers.RenderError(w, "404.html")
			return
		}
		// Если корневой — редирект на список трат
		http.Redirect(w, r, "/expenses", http.StatusSeeOther)
	})

	// 6. Оборачиваем роутер в Middleware логирования и защиты от паники (7 этап)
	// Порядок важен: сначала ловим панику, потом логируем (или наоборот, зависит от задачи)
	// Здесь: Логирование -> Восстановление -> Роутер
	handler := handlers.LoggingMiddleware(h.RecoveryMiddleware(mux))

	log.Println("Сервер запущен на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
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
				// Игнорируем ошибки дублирования колонок при повторном запуске
				log.Printf("Ошибка миграции %s: %v", f.Name(), err)
			}
		}
	}
}