package handlers

import (
	"html/template"
	"net/http"
	"strconv"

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
	UserEmail  string
}

// ListExpenses — список трат текущего пользователя с фильтрами.
func (h *Handler) ListExpenses(w http.ResponseWriter, r *http.Request) {
	// Достаем ID пользователя из контекста (его положило туда Middleware)
	userID, ok := r.Context().Value(UserIDKey).(int)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	categoryID, _ := strconv.Atoi(r.URL.Query().Get("category"))
	dateFrom := r.URL.Query().Get("from")
	dateTo := r.URL.Query().Get("to")

	// Передаем userID в репозиторий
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
	}{Categories: categories}
	templates.ExecuteTemplate(w, "add.html", data)
}

// CreateExpense — обработка формы добавления.
func (h *Handler) CreateExpense(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(UserIDKey).(int)
	r.ParseForm()

	amount, err := strconv.ParseFloat(r.FormValue("amount"), 64)
	if err != nil {
		http.Error(w, "Неверная сумма", http.StatusBadRequest)
		return
	}
	categoryID, _ := strconv.Atoi(r.FormValue("category_id"))

	e := models.Expense{
		Amount:      amount,
		Description: r.FormValue("description"),
		Date:        r.FormValue("date"),
		CategoryID:  categoryID,
	}
	// Передаем userID
	if err := h.Expenses.Create(userID, e); err != nil {
		http.Error(w, "Ошибка сохранения: "+err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther) // Лучше редиректить на /expenses, а не на /
}

// ShowEditForm — форма редактирования.
func (h *Handler) ShowEditForm(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(UserIDKey).(int)
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		http.Error(w, "Неверный id", http.StatusBadRequest)
		return
	}
	// Проверяем, что трата принадлежит юзеру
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
	}{Expense: e, Categories: categories}
	templates.ExecuteTemplate(w, "edit.html", data)
}

// UpdateExpense — обработка формы редактирования.
func (h *Handler) UpdateExpense(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(UserIDKey).(int)
	r.ParseForm()

	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "Неверный id", http.StatusBadRequest)
		return
	}
	amount, err := strconv.ParseFloat(r.FormValue("amount"), 64)
	if err != nil {
		http.Error(w, "Неверная сумма", http.StatusBadRequest)
		return
	}
	categoryID, _ := strconv.Atoi(r.FormValue("category_id"))

	e := models.Expense{
		ID:          id,
		Amount:      amount,
		Description: r.FormValue("description"),
		Date:        r.FormValue("date"),
		CategoryID:  categoryID,
	}
	// Передаем userID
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
	// Передаем userID
	if err := h.Expenses.Delete(id, userID); err != nil {
		http.Error(w, "Ошибка удаления: "+err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}