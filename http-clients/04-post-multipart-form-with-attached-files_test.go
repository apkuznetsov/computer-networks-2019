package httpclient

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestPostMultipart демонстрирует POST multipart/form-data с двумя приложенными
// «файлами» и полями формы. Исходный лабораторный пример отправлял форму на внешний
// echo-сервис и читал файлы с диска; здесь та же конструкция проверяется против
// httptest.Server, который разбирает multipart и сверяет поля и содержимое вложений —
// тест детерминирован и не требует интернета.
func TestPostMultipart(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			http.Error(w, "parse multipart: "+err.Error(), http.StatusBadRequest)
			return
		}
		if got := r.FormValue("description"); got != "Form values with attached files" {
			http.Error(w, "bad description field", http.StatusBadRequest)
			return
		}
		for i := 1; i <= 2; i++ {
			name := fmt.Sprintf("file%d", i)
			f, hdr, err := r.FormFile(name)
			if err != nil {
				http.Error(w, "missing file field "+name, http.StatusBadRequest)
				return
			}
			b, err := io.ReadAll(f)
			_ = f.Close()
			if err != nil {
				http.Error(w, "read "+name+": "+err.Error(), http.StatusBadRequest)
				return
			}
			if hdr.Filename != name+".txt" || string(b) != name+" payload" {
				http.Error(w, "bad contents of "+name, http.StatusBadRequest)
				return
			}
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	reqBody := new(bytes.Buffer)
	w := multipart.NewWriter(reqBody)
	for k, v := range map[string]string{
		"date":        time.Now().Format(time.RFC3339),
		"description": "Form values with attached files",
	} {
		err := w.WriteField(k, v)
		if err != nil {
			t.Fatal(err)
		}
	}

	for i := 1; i <= 2; i++ {
		name := fmt.Sprintf("file%d", i)
		filePart, err := w.CreateFormFile(name, name+".txt")
		if err != nil {
			t.Fatal(err)
		}

		if _, err = io.WriteString(filePart, name+" payload"); err != nil {
			t.Fatal(err)
		}
	}

	err := w.Close()
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(),
		30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		srv.URL+"/post", reqBody)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d; actual status %d: %s",
			http.StatusOK, resp.StatusCode, b)
	}
	t.Logf("\n%s", b)
}
