package main

import (
	"bytes"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func BenchmarkHTTP(b *testing.B) {
	for _, codec := range codecCases() {
		b.Run(codec.Name(), func(b *testing.B) {
			records := codec.prepare(b)
			b.Run("Preencoded", func(b *testing.B) {
				benchmarkHTTP(b, records, func(record benchmarkRecord) ([]byte, error) { return record.payload, nil })
			})
			b.Run("EncodePerRequest", func(b *testing.B) {
				benchmarkHTTP(b, records, func(record benchmarkRecord) ([]byte, error) { return codec.Serialize(record.input) })
			})
		})
	}
}

func benchmarkHTTP(b *testing.B, records []benchmarkRecord, encode func(benchmarkRecord) ([]byte, error)) {
	var next atomic.Uint64
	expected := records[0].payload
	mux := http.NewServeMux()
	mux.HandleFunc("GET /user", func(w http.ResponseWriter, r *http.Request) {
		index := (next.Add(1) - 1) % corpusSize
		payload, err := encode(records[index])
		if err != nil {
			http.Error(w, "encoding failed", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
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

	// Warm the connection and verify that successive requests rotate the payload.
	for _, record := range records[:2] {
		response, err := client.Get(url)
		if err != nil {
			b.Fatal(err)
		}
		body, err := io.ReadAll(response.Body)
		response.Body.Close()
		if err != nil || response.StatusCode != http.StatusOK || !bytes.Equal(body, record.payload) {
			b.Fatalf("warmup response: status=%d, bytes=%d, err=%v", response.StatusCode, len(body), err)
		}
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
