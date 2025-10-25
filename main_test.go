package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// общий помощник для GET-запросов к хендлеру
func doGet(t *testing.T, rawURL string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, rawURL, nil)
	w := httptest.NewRecorder()
	http.HandlerFunc(cafeHandler).ServeHTTP(w, req)
	return w
}

// превращаем строку "кафе, через запятую" в слайс
func parseCafeList(body string) []string {
	body = strings.TrimSpace(body)
	if body == "" {
		return []string{}
	}
	raw := strings.Split(body, ",")
	out := make([]string, 0, len(raw))
	for _, s := range raw {
		s = strings.TrimSpace(s)
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

// 1) из теории прошлого урока
func TestCafeWhenOk(t *testing.T) {
	resp := doGet(t, "/cafe?city=moscow")
	require.Equal(t, http.StatusOK, resp.Code)

	got := strings.TrimSpace(resp.Body.String())
	want := strings.Join(cafeList["moscow"], ", ")
	assert.Equal(t, want, got, "должны получить полный список кафе Москвы")
}

// 2) негативные сценарии (самостоятельная часть прошлого урока)
func TestCafeNegative(t *testing.T) {
	t.Run("missing city", func(t *testing.T) {
		resp := doGet(t, "/cafe")
		require.NotEqual(t, http.StatusOK, resp.Code)
	})

	t.Run("unknown city", func(t *testing.T) {
		resp := doGet(t, "/cafe?city=unknownville")
		require.NotEqual(t, http.StatusOK, resp.Code)
	})
}

// 3) проверка параметра count
func TestCafeCount(t *testing.T) {
	type tc struct {
		count int
		want  int
	}
	total := len(cafeList["moscow"])
	min := func(a, b int) int {
		if a < b {
			return a
		}
		return b
	}

	cases := []tc{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: min(total, 100)},
	}

	for _, c := range cases {
		t.Run("count="+strconv.Itoa(c.count), func(t *testing.T) {
			resp := doGet(t, "/cafe?city=moscow&count="+strconv.Itoa(c.count))
			require.Equal(t, http.StatusOK, resp.Code)

			gotList := parseCafeList(resp.Body.String())
			assert.Equal(t, c.want, len(gotList))
		})
	}
}

// 4) проверка параметра search
func TestCafeSearch(t *testing.T) {
	type tc struct {
		search    string
		wantCount int
	}
	cases := []tc{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	for _, c := range cases {
		t.Run("search="+c.search, func(t *testing.T) {
			resp := doGet(t, "/cafe?city=moscow&search="+url.QueryEscape(c.search))
			require.Equal(t, http.StatusOK, resp.Code)

			gotList := parseCafeList(resp.Body.String())
			assert.Equal(t, c.wantCount, len(gotList), "неверное количество результатов")

			needle := strings.ToLower(c.search)
			for _, name := range gotList {
				assert.Contains(t, strings.ToLower(name), needle, "каждый результат должен содержать подстроку поиска")
			}
		})
	}
}
