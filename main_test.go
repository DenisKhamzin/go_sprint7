package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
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

	type results struct {
		count int
		want  int
	}

	requests := map[string][]results{
		"moscow": {
			{count: 0, want: 0},
			{count: 1, want: 1},
			{count: 2, want: 2},
			{count: 100, want: 5},
		},
		"tula": {
			{count: 0, want: 0},
			{count: 1, want: 1},
			{count: 2, want: 2},
			{count: 100, want: 3},
		},
	}

	handler := http.HandlerFunc(mainHandle)

	//checking
	for city, r := range requests {
		for _, request := range r {
			url := fmt.Sprintf("/cafe?city=%s&count=%d", city, request.count)
			response := httptest.NewRecorder()
			req := httptest.NewRequest("GET", url, nil)

			handler.ServeHTTP(response, req)

			result := response.Body.String()
			slice := strings.Split(result, `,`)
			if result == "" {
				assert.Equal(t, request.want, 0)
			} else {
				assert.Equal(t, request.want, len(slice))
			}
		}
	}
}

func TestCafeSearch(t *testing.T) {

	type results struct {
		search    string
		wantCount int
	}

	requests := map[string][]results{
		"moscow": {
			{search: "", wantCount: 5},
			{search: "фасоль", wantCount: 0},
			{search: "кофе", wantCount: 2},
			{search: "вилка", wantCount: 1},
		},
		"tula": {
			{search: "", wantCount: 3},
			{search: "мир", wantCount: 1},
			{search: "завтрак", wantCount: 1},
			{search: "за", wantCount: 2},
		},
	}

	handler := http.HandlerFunc(mainHandle)

	//checking (по дефолту считаем, что вывод не ограничен значением count)
	for city, r := range requests {
		for _, request := range r {
			url := fmt.Sprintf("/cafe?city=%s&search=%s", city, request.search)
			response := httptest.NewRecorder()
			req := httptest.NewRequest("GET", url, nil)

			handler.ServeHTTP(response, req)

			result := response.Body.String()
			slice := strings.Split(result, `,`)
			if result == "" {
				assert.Equal(t, request.wantCount, 0)
			} else {
				assert.Equal(t, request.wantCount, len(slice))
			}
		}
	}
}
