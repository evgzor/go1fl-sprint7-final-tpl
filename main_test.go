package main

import (
	"fmt"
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
	requests := []struct {
		count int // передаваемое значение count
		want  int // ожидаемое количество кафе в ответе
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, min(len(cafeList["moscow"]), 100)},
	}
	handler := http.HandlerFunc(mainHandle)
	for _, v := range requests {
		response := httptest.NewRecorder()
		str := fmt.Sprintf("/cafe?city=moscow&count=%d", v.count)
		req := httptest.NewRequest("GET", str, nil)

		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)
		responceStr := strings.TrimSpace(response.Body.String())
		var cafes []string
		if strings.TrimSpace(responceStr) != "" {
			cafes = strings.Split(responceStr, ",")
		} else {
			cafes = []string{}
		}
		assert.Equal(t, v.want, len(cafes))
	}
}

func TestCafeSearch(t *testing.T) {
	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
		{"ложка", 1},
	}
	handler := http.HandlerFunc(mainHandle)

	for _, v := range requests {

		response := httptest.NewRecorder()
		str := fmt.Sprintf("/cafe?city=moscow&search=%v", v.search)
		req := httptest.NewRequest("GET", str, nil)

		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)
		responseStr := strings.TrimSpace(response.Body.String())
		responseStr = strings.ToLower(responseStr)
		var cafes []string
		if strings.TrimSpace(responseStr) != "" {
			cafes = strings.Split(responseStr, ",")
		} else {
			cafes = []string{}
		}

		for _, cafe := range cafes {
			assert.True(t, strings.Contains(cafe, strings.ToLower(v.search)))
		}

		assert.Equal(t, v.wantCount, len(cafes))

	}
}
