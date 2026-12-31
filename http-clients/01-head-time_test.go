package httpclient

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestHeadTime демонстрирует HEAD-запрос и заголовок Date (время сервера по RFC1123).
// Исходный лабораторный пример ходил на внешний сервис точного времени; здесь тот же
// приём проверяется против httptest.Server — тест детерминирован и не требует интернета
// (Go HTTP-сервер сам проставляет Date в ответ, как и оригинальный сервис).
func TestHeadTime(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodHead {
			http.Error(w, "HEAD only", http.StatusMethodNotAllowed)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	now := time.Now().Round(time.Second)
	resp, err := http.Head(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()

	date := resp.Header.Get("Date")
	if date == "" {
		t.Fatal("no Date header received from server")
	}

	dt, err := time.Parse(time.RFC1123, date)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("server: %s (skew %s)", dt, now.Sub(dt))
}
