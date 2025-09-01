package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMainHandlerWhenCountMoreThanTotal(t *testing.T) {
	totalCount := 4
	req := httptest.NewRequest(http.MethodGet, "/cafe?count=7&city=moscow", nil)
	responseRecorder := httptest.NewRecorder()
	handler := http.HandlerFunc(mainHandle)
	handler.ServeHTTP(responseRecorder, req)
	body := responseRecorder.Body.String()
	slice := strings.Split(body, ",")
	require.Equal(t, http.StatusOK, responseRecorder.Code)
	assert.Len(t, slice, totalCount)

}
func TestMainHandlerWhenStatucOk(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/cafe?count=4&city=moscow", nil)
	responseRecorder := httptest.NewRecorder()
	handler := http.HandlerFunc(mainHandle)
	handler.ServeHTTP(responseRecorder, req)
	status := responseRecorder.Code
	require.Equal(t, http.StatusOK, status)
	assert.NotEmpty(t, responseRecorder.Body.String())
}
func TestMainHandlerWhenWrongCity(t *testing.T) {
	err := "wrong city value"
	req := httptest.NewRequest(http.MethodGet, "/cafe?count=4&city=grozny", nil)
	responseRecorder := httptest.NewRecorder()
	handler := http.HandlerFunc(mainHandle)
	handler.ServeHTTP(responseRecorder, req)
	status := responseRecorder.Code
	require.Equal(t, http.StatusBadRequest, status)
	assert.Equal(t, err, responseRecorder.Body.String())
}
