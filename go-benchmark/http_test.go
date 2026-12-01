package main

import (
	"bytes"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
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
	payloadSize := len(records[0].payload)
	contentLength := strconv.Itoa(payloadSize)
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
		w.Header().Set("Content-Length", contentLength)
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

	getUser := func() []byte {
		response, err := client.Get(url)
		if err != nil {
			b.Fatal(err)
		}
		body, err := io.ReadAll(response.Body)
		response.Body.Close()
		if err != nil || response.StatusCode != http.StatusOK || len(body) != payloadSize {
			b.Fatalf("response: status=%d, bytes=%d, err=%v", response.StatusCode, len(body), err)
		}
		return body
	}

	// Warm the connection and verify a full rotation before timing requests.
	for i, record := range records {
		if !bytes.Equal(getUser(), record.payload) {
			b.Fatalf("unexpected HTTP response for record %d", i)
		}
	}

	b.ReportAllocs()
	for b.Loop() {
		getUser()
	}
	b.ReportMetric(float64(payloadSize), "payload-B")
}
