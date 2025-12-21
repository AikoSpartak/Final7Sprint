package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {

	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		URL        string
		StatusCode int
		Count      int
	}{
		{"/cafe?city=moscow&count=0", http.StatusOK, 0},
		{"/cafe?city=moscow&count=1", http.StatusOK, 1},
		{"/cafe?city=moscow&count=2", http.StatusOK, 2},
		{"/cafe?city=moscow&count=100", http.StatusOK, min(len(cafeList["moscow"]), 100)},
		{"/cafe?city=tula&count=0", http.StatusOK, 0},
		{"/cafe?city=tula&count=1", http.StatusOK, 1},
		{"/cafe?city=tula&count=2", http.StatusOK, 2},
		{"/cafe?city=tula&count=100", http.StatusOK, min(len(cafeList["tula"]), 100)},
	}

	for _, w := range requests {

		response := httptest.NewRecorder()
		request := httptest.NewRequest("GET", w.URL, nil)

		handler.ServeHTTP(response, request)
		require.Equal(t, w.StatusCode, response.Code)

		body := strings.TrimSpace(response.Body.String())

		if body == "" {
			continue
		}

		bodySlice := strings.Split(body, ",")

		assert.Equal(t, w.Count, len(bodySlice))

	}

}

func TestCafeSearch(t *testing.T) {

	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{"/cafe?city=moscow&search=фасоль", 0},
		{"/cafe?city=moscow&search=кофе", 2},
		{"/cafe?city=moscow&search=вилка", 1},
	}

	for _, v := range requests {

		request := httptest.NewRequest("GET", v.search, nil)

		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		assert.Equal(t, http.StatusOK, response.Code)

		// получаем значение тела ответа
		stringBody := response.Body.String()

		// проверяем, если значение тела пустое, то пропускаем итерацию (оно должно равняться 0)
		if stringBody == "" {
			continue
		}

		// разделяем строку на слайс строк
		sliceBody := strings.Split(stringBody, ",")

		// тестироуем ожидаемое и фактическое значение
		assert.Equal(t, v.wantCount, len(sliceBody))
	}
}
