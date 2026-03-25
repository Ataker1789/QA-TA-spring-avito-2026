package http_helper

import (
	"io"
	"log"
	"net/http"
	"testing"

	"QA-TA-SPRING-2026/Task2.1/internal/utils"

	"github.com/stretchr/testify/require"
)

// ReadResponseBody читает body из response и закрывает connection
func ReadResponseBody(t testing.TB, resp *http.Response) string {
	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Printf("warning: failed to close response body: %v", err)
		}
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read response body: %v", err)
	}
	return string(body)
}

// AssertStatusCode проверяет status code и возвращает body
func AssertStatusCode(t testing.TB, resp *http.Response, expectedStatusCode int) string {
	body := ReadResponseBody(t, resp)

	// Проверяем, что Content-Type содержит application/json (если есть тело)
	if len(body) > 0 {
		contentType := resp.Header.Get("Content-Type")
		require.Contains(t, contentType, "application/json",
			"Ожидался Content-Type application/json, получен %s", contentType)
	}

	require.Equalf(t, expectedStatusCode, resp.StatusCode,
		"Ожидался HTTP status %d, получен %d. Body: %s",
		expectedStatusCode, resp.StatusCode, body)

	utils.LogWithLabelAndTimeStamp("HTTP", "Status: "+resp.Status)

	return body
}
