package main

import (
	"bytes"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func BenchmarkHTTP(b *testing.B) {
	for _, codec := range codecCases() {
		b.Run(codec.Name(), func(b *testing.B) {
			payload := codec.prepare(b)
			b.Run("Preencoded", func(b *testing.B) {
				benchmarkHTTP(b, payload, func() ([]byte, error) { return payload, nil })
			})
			b.Run("EncodePerRequest", func(b *testing.B) {
				benchmarkHTTP(b, payload, func() ([]byte, error) { return codec.Serialize(codec.input) })
			})
		})
	}
}

func benchmarkHTTP(b *testing.B, expected []byte, encode func() ([]byte, error)) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /user", func(w http.ResponseWriter, r *http.Request) {
		payload, err := encode()
		if err != nil {
			http.Error(w, "encoding failed", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write(payload)
	})
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		b.Fatal(err)
	}
	server := &httptest.Server{Listener: listener, Config: &http.Server{Handler: mux}}
	server.Start()
	defer server.Close()
	client := server.Client()
	client.Timeout = 5 * time.Second
	url := server.URL + "/user"

	// Warm the connection and verify the response before starting the timer.
	response, err := client.Get(url)
	if err != nil {
		b.Fatal(err)
	}
	body, err := io.ReadAll(response.Body)
	response.Body.Close()
	if err != nil || response.StatusCode != http.StatusOK || !bytes.Equal(body, expected) {
		b.Fatalf("warmup response: status=%d, bytes=%d, err=%v", response.StatusCode, len(body), err)
	}

	b.ReportAllocs()
	for b.Loop() {
		response, err := client.Get(url)
		if err != nil {
			b.Fatal(err)
		}
		size, err := io.Copy(io.Discard, response.Body)
		response.Body.Close()
		if err != nil || response.StatusCode != http.StatusOK || size != int64(len(expected)) {
			b.Fatalf("response: status=%d, bytes=%d, err=%v", response.StatusCode, size, err)
		}
	}
	b.ReportMetric(float64(len(expected)), "payload-B")
}
