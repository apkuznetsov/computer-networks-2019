package httpclient

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestMiddlewareBlocksTrace проверяет фикс в 07-middleware.go: отклонённый
// метод (TRACE) должен получить 405 и НЕ доходить до следующего обработчика.
func TestMiddlewareBlocksTrace(t *testing.T) {
	nextCalled := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})

	req := httptest.NewRequest(http.MethodTrace, "http://test/", nil)
	rec := httptest.NewRecorder()
	Middleware(next).ServeHTTP(rec, req)

	if nextCalled {
		t.Fatal("middleware must not call next handler for TRACE")
	}
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d; got %d", http.StatusMethodNotAllowed, rec.Code)
	}
}
