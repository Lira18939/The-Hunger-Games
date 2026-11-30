package handlers

import (
	"html/template"
	"net/http"
	"strconv"
	"strings"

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
	
	// Передаем пустую структуру Expense для формы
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

	// Собираем данные, чтобы вернуть их в форму при ошибке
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

	// --- ВАЛИДАЦИЯ ---
	errMsg := validateExpense(amountStr, description, date)
	if errMsg != "" {
		data.Error = errMsg
		templates.ExecuteTemplate(w, "add.html", data)
		return
	}

	// Если всё ок — сохраняем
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

	// --- ВАЛИДАЦИЯ ПРИ РЕДАКТИРОВАНИИ ---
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

// --- ВСПОМОГАТЕЛЬНЫЕ ФУНКЦИИ ДЛЯ 7 ЭТАПА ---

// validateExpense проверяет корректность введенных данных и возвращает текст ошибки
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

// RenderError — вспомогательная функция для отображения страниц ошибок (404, 500)
func RenderError(w http.ResponseWriter, tmplName string) {
	templates.ExecuteTemplate(w, tmplName, nil)
}