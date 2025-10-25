package main

import (
	"net/http"
	"strconv"
	"strings"
)

// База кафе по городам (порядок в слайсах — важен для тестов)
var cafeList = map[string][]string{
	"moscow": {
		"Мир кофе",
		"Кофе и булочка",
		"Ложка и вилка",
		"Поздний завтрак",
	},
	"tula": {
		"Пир и мир",
		"Красиво есть не запретишь",
		"Поздний завтрак",
	},
}

// Именованный обработчик, на который ссылаются тесты
func cafeHandler(w http.ResponseWriter, r *http.Request) {
	// обязательный параметр city
	city := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("city")))
	if city == "" {
		http.Error(w, "missing city", http.StatusBadRequest)
		return
	}
	list, ok := cafeList[city]
	if !ok {
		http.Error(w, "unknown city", http.StatusBadRequest)
		return
	}

	// необязательный параметр search: фильтр по подстроке без учёта регистра
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	if search != "" {
		needle := strings.ToLower(search)
		filtered := make([]string, 0, len(list))
		for _, name := range list {
			if strings.Contains(strings.ToLower(name), needle) {
				filtered = append(filtered, name)
			}
		}
		list = filtered
	}

	// необязательный параметр count: ограничение количества результатов
	if v := strings.TrimSpace(r.URL.Query().Get("count")); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			if n <= 0 {
				list = []string{}
			} else if n < len(list) {
				list = list[:n]
			}
		}
	}

	// ответ — одна строка, элементы через запятую
	_, _ = w.Write([]byte(strings.Join(list, ", ")))
}

// Локальный запуск сервера (для ручной проверки)
// go run .
func main() {
	http.HandleFunc("/cafe", cafeHandler)
	http.ListenAndServe(":8080", nil)
}
