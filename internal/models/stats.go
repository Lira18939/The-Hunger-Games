package models

// Для графика по категориям
type CategoryStat struct {
	Name  string  `json:"name"`
	Total float64 `json:"total"`
}

// Для графика по месяцам
type MonthStat struct {
	Month string  `json:"month"`
	Total float64 `json:"total"`
}