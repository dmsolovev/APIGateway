package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// Жестко заданные новости
var newsList = []NewsShortDetailed{
	{ID: 1, Title: "Go Language Released", Summary: "A new version of Go released today."},
	{ID: 2, Title: "Tech Conference 2023", Summary: "Annual conference to be held next month."},
	{ID: 3, Title: "New Features in Go", Summary: "Discussing generics and more."},
}

var newsDetailData = map[int]NewsFullDetailed{
	1: {
		ID:      1,
		Title:   "Go Language Released",
		Content: "Go 1.20 was officially released and it includes many improvements.",
		Tags:    []string{"Programming", "Go", "Release"},
	},
	2: {
		ID:      2,
		Title:   "Tech Conference 2023",
		Content: "The biggest tech conference this year will be held in Silicon Valley.",
		Tags:    []string{"Conference", "Tech"},
	},
	3: {
		ID:      3,
		Title:   "New Features in Go",
		Content: "Go introduced generics, making code more flexible and reusable.",
		Tags:    []string{"Go", "Features"},
	},
}

const perPage = 2

// GET /news?s=search&page=1
func newsListHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Поиск
	query := strings.ToLower(r.URL.Query().Get("s"))

	// Постранично
	pageStr := r.URL.Query().Get("page")
	page := 1
	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	}

	// Фильтрация по названию
	filtered := []NewsShortDetailed{}
	for _, n := range newsList {
		if query == "" || strings.Contains(strings.ToLower(n.Title), query) {
			filtered = append(filtered, n)
		}
	}

	totalItems := len(filtered)
	totalPages := (totalItems + perPage - 1) / perPage

	// Срез страницы
	start := (page - 1) * perPage
	end := start + perPage
	if start > totalItems {
		start = totalItems
	}
	if end > totalItems {
		end = totalItems
	}
	paged := filtered[start:end]

	resp := struct {
		Items      []NewsShortDetailed `json:"items"`
		Pagination Pagination          `json:"pagination"`
	}{
		Items: paged,
		Pagination: Pagination{
			Page:       page,
			PerPage:    perPage,
			TotalPages: totalPages,
			TotalItems: totalItems,
		},
	}
	json.NewEncoder(w).Encode(resp)
}

// GET /news/filter (аналогично фильтрация новостей по заголовку, упрощено)
func newsFilterHandler(w http.ResponseWriter, r *http.Request) {
	newsListHandler(w, r) // для демо используем тот же обработчик
}

// GET /news/detail?id=X
func newsDetailHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid or missing id parameter", http.StatusBadRequest)
		return
	}

	detail, found := newsDetailData[id]
	if !found {
		http.Error(w, "News not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(detail)
}

// POST /comment/add
// Тело JSON: { "news_id": int, "parent_id": *int (optional), "author": string, "message": string }
// Здесь реальная запись в in-memory, и проверка через внешний сервис цензуры запускается через асинхронность (тут упрощено, см. будущие этапы)
func addCommentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	type Req struct {
		NewsID    int    `json:"news_id"`
		ParentID  *int   `json:"parent_id,omitempty"`
		Author    string `json:"author"`
		Message   string `json:"message"`
		RequestID string `json:"request_id,omitempty"`
	}

	var req Req
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil || req.NewsID == 0 || req.Author == "" || req.Message == "" {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Имитация обращения к сервису цензуры (этап 6), можно позже модифицировать
	forbiddenWords := []string{"qwerty", "йцукен", "zxvbnm"}
	contentLower := strings.ToLower(req.Message)
	for _, word := range forbiddenWords {
		if strings.Contains(contentLower, word) {
			http.Error(w, "Comment blocked by censorship", http.StatusBadRequest)
			return
		}
	}

	comment := AddComment(req.NewsID, req.Author, req.Message, req.ParentID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(comment)
}

// GET /comment/list?news_id=X
func getCommentsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	newsIDStr := r.URL.Query().Get("news_id")
	newsID, err := strconv.Atoi(newsIDStr)
	if err != nil || newsID <= 0 {
		http.Error(w, "Invalid or missing news_id", http.StatusBadRequest)
		return
	}

	comments := GetComments(newsID)
	json.NewEncoder(w).Encode(comments)
}

// Этап 3: асинхронный запрос агрегирования новости и комментариев
// GET /news/aggregate?id=X&request_id=...
func getAggregatedNewsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idStr := r.URL.Query().Get("id")
	requestID := r.URL.Query().Get("request_id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid or missing id parameter", http.StatusBadRequest)
		return
	}

	type result struct {
		name string
		data interface{}
		err  error
	}

	var wg sync.WaitGroup
	resultCh := make(chan result, 2)

	wg.Add(2)

	// Запрос детальной новости
	go func() {
		defer wg.Done()
		detail, ok := newsDetailData[id]
		if !ok {
			resultCh <- result{name: "news", err: http.ErrNoLocation}
			return
		}
		resultCh <- result{name: "news", data: detail}
	}()

	// Запрос комментариев
	go func() {
		defer wg.Done()
		cmts := GetComments(id)
		resultCh <- result{name: "comments", data: cmts}
	}()

	wg.Wait()
	close(resultCh)

	response := struct {
		News      NewsFullDetailed `json:"news"`
		Comments  []Comment        `json:"comments"`
		RequestID string           `json:"request_id,omitempty"`
	}{RequestID: requestID}

	var hasErr bool
	for res := range resultCh {
		if res.err != nil {
			hasErr = true
			break
		}
		switch res.name {
		case "news":
			response.News = res.data.(NewsFullDetailed)
		case "comments":
			response.Comments = res.data.([]Comment)
		}
	}

	if hasErr {
		http.Error(w, "Error fetching aggregated data", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(response)
}

// Функция запуска HTTP-сервера и регистрации роутов с middleware
func StartServer() {
	mux := http.NewServeMux()

	mux.HandleFunc("/news", newsListHandler)
	mux.HandleFunc("/news/filter", newsFilterHandler)
	mux.HandleFunc("/news/detail", newsDetailHandler)
	mux.HandleFunc("/comment/add", addCommentHandler)
	mux.HandleFunc("/comment/list", getCommentsHandler)
	mux.HandleFunc("/news/aggregate", getAggregatedNewsHandler)

	// Оборачиваем в middleware логирования
	handler := LoggingMiddleware(mux)

	server := &http.Server{
		Addr:    ":8080",
		Handler: handler,
	}

	log.Println("[*] HTTP server is started on localhost:8080")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("HTTP server failed: %v", err)
	}
	log.Println("[*] HTTP server has been stopped")
}
