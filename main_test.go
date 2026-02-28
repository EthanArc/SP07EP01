package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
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

func TestCafeCount(t *testing.T) { // Task1. Checking difrent count parametres withh testCafeCount funcion

	handler := http.HandlerFunc(mainHandle)

	CafMoscow := len(cafeList["moscow"]) // Restrants on town moscow
	MinCafMoscow := min(100, CafMoscow)  // Min 100 or restantrs in moscow
	needToCheck := []struct {            //Test data
		asIs int
		toBe int
	}{
		{asIs: 0, toBe: 0},
		{asIs: 1, toBe: 1},
		{asIs: 2, toBe: 2},
		{asIs: 100, toBe: MinCafMoscow},
	}

	for _, v := range needToCheck { // Cheking all testin data

		answ := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/cafe?city=moscow&count="+strconv.Itoa(v.asIs), nil)

		handler.ServeHTTP(answ, req)

		assert.Equal(t, http.StatusOK, answ.Code) // Comparing

		if strings.TrimSpace(answ.Body.String()) == "" {
			assert.Equal(t, 0, v.toBe)
			continue
		}

		assert.Equal(t, v.toBe, len(strings.Split(strings.TrimSpace(answ.Body.String()), ",")))
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/cafe?city=moscow&search="+v.search, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)

		body := strings.TrimSpace(response.Body.String())
		if body == "" {
			assert.Equal(t, 0, v.wantCount)
			continue
		}

		restr := strings.Split(body, ",")

		assert.Equal(t, v.wantCount, len(restr))

		for _, cafe := range restr {
			assert.True(t, strings.Contains(strings.ToLower(cafe), strings.ToLower(v.search)))
		}
	}
}
