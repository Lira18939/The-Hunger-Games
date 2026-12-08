package handlers

import (
	"encoding/csv"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"

	"expense-tracker/internal/models"
	"expense-tracker/internal/repository"
)

// Контекстный ключ для передачи ID пользователя
type contextKey string

const UserIDKey contextKey = "userID"

var templates = template.Must(template.ParseGlob("web/templates/*.html"))

// Handler хранит все репозитории, чтобы обработчики имели к ним доступ
type Handler struct {
	Expenses *repository.ExpenseRepository
	Users    *repository.UserRepository
	Sessions *repository.SessionRepository
}

// NewHandler — создает новый обработчик
func NewHandler(expenses *repository.ExpenseRepository, users *repository.UserRepository, sessions *repository.SessionRepository) *Handler {
	return &Handler{
		Expenses: expenses,
		Users:    users,
		Sessions: sessions,
	}
}

// filterData — данные, передаваемые в шаблон index.html.
type filterData struct {
	Expenses   []models.Expense
	Categories []models.Category
	CategoryID int
	DateFrom   string
	DateTo     string
}

// ListExpenses — список трат текущего пользователя с фильтрами.
func (h *Handler) ListExpenses(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(UserIDKey).(int)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	categoryID, _ := strconv.Atoi(r.URL.Query().Get("category"))
	dateFrom := r.URL.Query().Get("from")
	dateTo := r.URL.Query().Get("to")

	expenses, err := h.Expenses.GetFiltered(userID, categoryID, dateFrom, dateTo)
	if err != nil {
		http.Error(w, "Ошибка получения трат: "+err.Error(), http.StatusInternalServerError)
		return
	}

	categories, err := h.Expenses.GetAllCategories()
	if err != nil {
		http.Error(w, "Ошибка получения категорий: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := filterData{
		Expenses:   expenses,
		Categories: categories,
		CategoryID: categoryID,
		DateFrom:   dateFrom,
		DateTo:     dateTo,
	}
	templates.ExecuteTemplate(w, "index.html", data)
}

// ShowAddForm — форма добавления.
func (h *Handler) ShowAddForm(w http.ResponseWriter, r *http.Request) {
	categories, err := h.Expenses.GetAllCategories()
	if err != nil {
		http.Error(w, "Ошибка категорий", http.StatusInternalServerError)
		return
	}
	data := struct {
		Categories []models.Category
		Expense    models.Expense
		Error      string
	}{
		Categories: categories,
		Expense:    models.Expense{},
	}
	templates.ExecuteTemplate(w, "add.html", data)
}

// CreateExpense — обработка формы добавления (с валидацией).
func (h *Handler) CreateExpense(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(UserIDKey).(int)
	r.ParseForm()

	amountStr := r.FormValue("amount")
	description := r.FormValue("description")
	date := r.FormValue("date")
	categoryID, _ := strconv.Atoi(r.FormValue("category_id"))

	amount, _ := strconv.ParseFloat(amountStr, 64)
	e := models.Expense{
		Amount:      amount,
		Description: description,
		Date:        date,
		CategoryID:  categoryID,
	}

	categories, _ := h.Expenses.GetAllCategories()
	data := struct {
		Categories []models.Category
		Expense    models.Expense
		Error      string
	}{
		Categories: categories,
		Expense:    e,
	}

	errMsg := validateExpense(amountStr, description, date)
	if errMsg != "" {
		data.Error = errMsg
		templates.ExecuteTemplate(w, "add.html", data)
		return
	}

	if err := h.Expenses.Create(userID, e); err != nil {
		http.Error(w, "Ошибка сохранения: "+err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

// ShowEditForm — форма редактирования.
func (h *Handler) ShowEditForm(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(UserIDKey).(int)
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		http.Error(w, "Неверный id", http.StatusBadRequest)
		return
	}

	e, err := h.Expenses.GetByID(id, userID)
	if err != nil {
		http.Error(w, "Трата не найдена или нет доступа", http.StatusNotFound)
		return
	}

	categories, err := h.Expenses.GetAllCategories()
	if err != nil {
		http.Error(w, "Ошибка категорий", http.StatusInternalServerError)
		return
	}

	data := struct {
		Expense    models.Expense
		Categories []models.Category
		Error      string
	}{
		Expense:    e,
		Categories: categories,
	}
	templates.ExecuteTemplate(w, "edit.html", data)
}

// UpdateExpense — обработка формы редактирования.
func (h *Handler) UpdateExpense(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(UserIDKey).(int)
	r.ParseForm()

	id, _ := strconv.Atoi(r.FormValue("id"))
	amountStr := r.FormValue("amount")
	description := r.FormValue("description")
	date := r.FormValue("date")
	categoryID, _ := strconv.Atoi(r.FormValue("category_id"))

	amount, _ := strconv.ParseFloat(amountStr, 64)
	e := models.Expense{
		ID:          id,
		Amount:      amount,
		Description: description,
		Date:        date,
		CategoryID:  categoryID,
	}

	categories, _ := h.Expenses.GetAllCategories()
	data := struct {
		Expense    models.Expense
		Categories []models.Category
		Error      string
	}{
		Expense:    e,
		Categories: categories,
	}

	errMsg := validateExpense(amountStr, description, date)
	if errMsg != "" {
		data.Error = errMsg
		templates.ExecuteTemplate(w, "edit.html", data)
		return
	}

	if err := h.Expenses.Update(e, userID); err != nil {
		http.Error(w, "Ошибка обновления: "+err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

// DeleteExpense — удаление траты.
func (h *Handler) DeleteExpense(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(UserIDKey).(int)
	r.ParseForm()

	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "Неверный id", http.StatusBadRequest)
		return
	}

	if err := h.Expenses.Delete(id, userID); err != nil {
		http.Error(w, "Ошибка удаления: "+err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

// --- ВСПОМОГАТЕЛЬНЫЕ ФУНКЦИИ ---

func validateExpense(amountStr, description, date string) string {
	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil || amount <= 0 {
		return "Сумма должна быть положительным числом"
	}
	if len(strings.TrimSpace(description)) < 3 {
		return "Описание должно быть не менее 3 символов"
	}
	if date == "" {
		return "Выберите дату"
	}
	return ""
}

func RenderError(w http.ResponseWriter, tmplName string) {
	templates.ExecuteTemplate(w, tmplName, nil)
}

// ExportCSV — выгружает отфильтрованные траты в формате CSV
func (h *Handler) ExportCSV(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(UserIDKey).(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	categoryID, _ := strconv.Atoi(r.URL.Query().Get("category"))
	dateFrom := r.URL.Query().Get("from")
	dateTo := r.URL.Query().Get("to")

	expenses, err := h.Expenses.GetFiltered(userID, categoryID, dateFrom, dateTo)
	if err != nil {
		http.Error(w, "Ошибка получения данных: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=expenses.csv")

	w.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(w)
	writer.Comma = ';'
	defer writer.Flush()

	writer.Write([]string{"ID", "Сумма", "Описание", "Дата", "Категория"})

	for _, e := range expenses {
		// Форматируем дату и добавляем невидимый пробел в конце, 
		// чтобы Excel не воспринимал её как дату (и не прятал за #######)
		formattedDate := e.Date
		if t, err := time.Parse("2006-01-02", e.Date); err == nil {
			formattedDate = t.Format("02.01.2006") + " " // <--- ТУТ ПРОБЕЛ
		}

		writer.Write([]string{
			strconv.Itoa(e.ID),
			strconv.FormatFloat(e.Amount, 'f', 2, 64),
			e.Description,
			formattedDate,
			e.CategoryName,
		})
	}
}