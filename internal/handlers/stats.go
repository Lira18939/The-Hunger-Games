package handlers

import (
	"encoding/json"
	"net/http"
)

// StatsPage — отдает HTML страницу со статистикой
func (h *Handler) StatsPage(w http.ResponseWriter, r *http.Request) {
	templates.ExecuteTemplate(w, "stats.html", nil)
}

// ApiStatsByCategory — отдает JSON для круговой диаграммы
func (h *Handler) ApiStatsByCategory(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(UserIDKey).(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	stats, err := h.Expenses.GetStatsByCategory(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// ApiStatsByMonth — отдает JSON для столбчатой диаграммы
func (h *Handler) ApiStatsByMonth(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(UserIDKey).(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	stats, err := h.Expenses.GetStatsByMonth(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}