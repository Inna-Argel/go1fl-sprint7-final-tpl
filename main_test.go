package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeWhenOk(t *testing.T) {
	req := httptest.NewRequest("GET", "/cafe?city=moscow&count=2", nil)
	rec := httptest.NewRecorder()
	mainHandle(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	body := strings.TrimSpace(rec.Body.String())
	cafes := strings.Split(body, ",")
	assert.Len(t, cafes, 2, "Expected 2 cafes")
}

func TestCafeNegative(t *testing.T) {
	req := httptest.NewRequest("GET", "/cafe?city=paris&count=2", nil)
	rec := httptest.NewRecorder()
	mainHandle(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	body := strings.TrimSpace(rec.Body.String())
	assert.Equal(t, "unknown city", body)
}

func TestCafeCount(t *testing.T) {
	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, len(cafeList["moscow"])},
	}

	for _, tt := range requests {
		url := "/cafe?city=moscow&count=" + strconv.Itoa(tt.count)
		req := httptest.NewRequest("GET", url, nil)
		rec := httptest.NewRecorder()
		mainHandle(rec, req)

		require.Equal(t, http.StatusOK, rec.Code, "count=%d", tt.count)

		body := strings.TrimSpace(rec.Body.String())
		var cafes []string
		if body == "" {
			cafes = []string{}
		} else {
			cafes = strings.Split(body, ",")
		}
		assert.Len(t, cafes, tt.want, "для count=%d ожидалось %d кафе, получено %d", tt.count, tt.want, len(cafes))
	}
}

func TestCafeSearch(t *testing.T) {
	requests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, tt := range requests {
		url := "/cafe?city=moscow&search=" + tt.search
		req := httptest.NewRequest("GET", url, nil)
		rec := httptest.NewRecorder()
		mainHandle(rec, req)

		require.Equal(t, http.StatusOK, rec.Code, "search=%s", tt.search)

		body := strings.TrimSpace(rec.Body.String())
		var cafes []string
		if body == "" {
			cafes = []string{}
		} else {
			cafes = strings.Split(body, ",")
		}

		assert.Len(t, cafes, tt.wantCount, "для search=%s ожидалось %d кафе, получено %d", tt.search, tt.wantCount, len(cafes))

		for _, cafe := range cafes {
			assert.True(t, strings.Contains(strings.ToLower(cafe), strings.ToLower(tt.search)),
				"кафе '%s' не содержит подстроку '%s'", cafe, tt.search)
		}
	}
}
