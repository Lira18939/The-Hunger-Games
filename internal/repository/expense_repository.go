package repository

import (
	"database/sql"

	"expense-tracker/internal/models"
)

// ExpenseRepository — слой доступа к таблице expenses.
type ExpenseRepository struct {
	db *sql.DB
}

// NewExpenseRepository создаёт репозиторий.
func NewExpenseRepository(db *sql.DB) *ExpenseRepository {
	return &ExpenseRepository{db: db}
}

// Create — добавить трату (теперь привязана к userID).
func (r *ExpenseRepository) Create(userID int, e models.Expense) error {
	_, err := r.db.Exec(
		"INSERT INTO expenses (user_id, amount, description, date, category_id) VALUES (?, ?, ?, ?, ?)",
		userID, e.Amount, e.Description, e.Date, e.CategoryID,
	)
	return err
}

// GetByID — получить одну трату (только если она принадлежит userID).
func (r *ExpenseRepository) GetByID(id int, userID int) (models.Expense, error) {
	var e models.Expense
	err := r.db.QueryRow(`
		SELECT e.id, e.amount, e.description, e.date,
		       COALESCE(e.category_id, 0),
		       COALESCE(c.name, '')
		FROM expenses e
		LEFT JOIN categories c ON e.category_id = c.id
		WHERE e.id = ? AND e.user_id = ?`, id, userID,
	).Scan(&e.ID, &e.Amount, &e.Description, &e.Date, &e.CategoryID, &e.CategoryName)
	return e, err
}

// Update — обновить трату (только свою).
func (r *ExpenseRepository) Update(e models.Expense, userID int) error {
	_, err := r.db.Exec(
		"UPDATE expenses SET amount = ?, description = ?, date = ?, category_id = ? WHERE id = ? AND user_id = ?",
		e.Amount, e.Description, e.Date, e.CategoryID, e.ID, userID,
	)
	return err
}

// Delete — удалить трату (только свою).
func (r *ExpenseRepository) Delete(id int, userID int) error {
	_, err := r.db.Exec("DELETE FROM expenses WHERE id = ? AND user_id = ?", id, userID)
	return err
}

// GetFiltered — получить траты с фильтрами (только текущего пользователя).
func (r *ExpenseRepository) GetFiltered(userID int, categoryID int, dateFrom, dateTo string) ([]models.Expense, error) {
	query := `
		SELECT e.id, e.amount, e.description, e.date,
		       COALESCE(e.category_id, 0),
		       COALESCE(c.name, '')
		FROM expenses e
		LEFT JOIN categories c ON e.category_id = c.id
		WHERE e.user_id = ?` // <-- ТЕПЕРЬ ТУТ ПРОВЕРКА НА ПОЛЬЗОВАТЕЛЯ

	args := []interface{}{userID} // <-- userID всегда первый аргумент

	if categoryID > 0 {
		query += " AND e.category_id = ?"
		args = append(args, categoryID)
	}
	if dateFrom != "" {
		query += " AND e.date >= ?"
		args = append(args, dateFrom)
	}
	if dateTo != "" {
		query += " AND e.date <= ?"
		args = append(args, dateTo)
	}
	query += " ORDER BY e.id DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.Expense
	for rows.Next() {
		var e models.Expense
		if err := rows.Scan(&e.ID, &e.Amount, &e.Description, &e.Date, &e.CategoryID, &e.CategoryName); err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, rows.Err()
}

// GetAllCategories — получить все категории (они общие для всех, тут ничего не меняем).
func (r *ExpenseRepository) GetAllCategories() ([]models.Category, error) {
	rows, err := r.db.Query("SELECT id, name FROM categories ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		result = append(result, c)
	}
	return result, rows.Err()
}
// GetStatsByCategory — сумма трат по категориям для конкретного пользователя
func (r *ExpenseRepository) GetStatsByCategory(userID int) ([]models.CategoryStat, error) {
	rows, err := r.db.Query(`
		SELECT c.name, SUM(e.amount) 
		FROM expenses e
		JOIN categories c ON e.category_id = c.id
		WHERE e.user_id = ?
		GROUP BY c.name`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []models.CategoryStat
	for rows.Next() {
		var s models.CategoryStat
		if err := rows.Scan(&s.Name, &s.Total); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, rows.Err()
}

// GetStatsByMonth — сумма трат по месяцам за текущий год
func (r *ExpenseRepository) GetStatsByMonth(userID int) ([]models.MonthStat, error) {
	rows, err := r.db.Query(`
		SELECT strftime('%m', e.date) as month, SUM(e.amount) 
		FROM expenses e
		WHERE e.user_id = ?
		GROUP BY month
		ORDER BY month`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []models.MonthStat
	for rows.Next() {
		var s models.MonthStat
		if err := rows.Scan(&s.Month, &s.Total); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, rows.Err()
}