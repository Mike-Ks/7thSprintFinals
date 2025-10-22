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

// проверяет работу сервера при разных значениях параметра count
func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	counts := []struct {
		count int // передаваемое значение count
		want  int // ожидаемое количество кафе в ответе
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, len(cafeList["moscow"])},
	}

	//создаю цикл, формирующий запрос
	for _, v := range counts {
		response := httptest.NewRecorder()
		request := fmt.Sprintf("/cafe?city=moscow&count=%d", v.count)
		req := httptest.NewRequest("GET", request, nil)
		handler.ServeHTTP(response, req)

		//проверяем успешность статуса запроса
		require.Equal(t, http.StatusOK, response.Code)

		//разбираем response и получаем из него количество записей, разделённых запятой
		body := strings.TrimSpace(response.Body.String())
		if body == "" {
			assert.Equal(t, v.want, 0)
			continue
		}
		receivedNumber := len(strings.Split(body, ","))

		//сравниваем полученное количество записей с желаемым
		assert.Equal(t, v.want, receivedNumber)

	}
}

// проверяет результат поиска кафе по указанной подстроке в параметре search
func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	//создаю цикл, формирующий запрос
	for _, v := range requests {
		var foundCount int
		response := httptest.NewRecorder()
		request := fmt.Sprintf("/cafe?city=moscow&search=%s", v.search)
		req := httptest.NewRequest("GET", request, nil)
		handler.ServeHTTP(response, req)

		//проверяем успешность статуса запроса
		require.Equal(t, http.StatusOK, response.Code)

		//разбираем response и получаем из него строку с кафе через запятую
		foundList := strings.TrimSpace(response.Body.String())
		//проверяем кейс "такое кафе не найдено", пустая строка
		if foundList == "" {
			assert.Equal(t, v.wantCount, 0)
			continue
		}
		//цикл поиска по отдельным кафе из полученного списка
		//в этом цикле и проверяем каждое кафе на соответствие поиску, и получаем количество найденных кафе
		for _, cafe := range strings.Split(foundList, ",") {

			if strings.Contains(strings.ToLower(cafe), strings.ToLower(v.search)) {
				foundCount++
			} else {
				//добавил кейс, когда сервер отфильтровал некорректно, но количество совпало
				//в задании про это не говорится, но пусть будет
				t.Errorf("filter mismatch: cafe %q does not contain substring %q", cafe, v.search)
			}
		}

		//проверяем количество найденных кафе
		assert.Equal(t, v.wantCount, foundCount)
	}

}
