package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

// lokiWriter queues each log line, without ever blocking the app
type lokiWriter chan [2]string

func (w lokiWriter) Write(line []byte) (int, error) {
	select {
	case w <- [2]string{fmt.Sprint(time.Now().UnixNano()), string(bytes.TrimSpace(line))}:
	default:
	}
	return len(line), nil
}

// initLoki also sends the logs to Loki when LOKI_URL is set
func initLoki() {
	url := os.Getenv("LOKI_URL")
	if url == "" {
		return
	}
	queue := make(lokiWriter, 100)
	client := http.Client{Timeout: 5 * time.Second}
	go func() {
		for line := range queue {
			body, _ := json.Marshal(map[string]any{"streams": []any{map[string]any{
				"stream": map[string]string{"app": "quelpoke"},
				"values": [][2]string{line},
			}}})
			if resp, err := client.Post(url+"/loki/api/v1/push", "application/json", bytes.NewReader(body)); err == nil {
				resp.Body.Close()
			}
		}
	}()
	log.SetOutput(io.MultiWriter(os.Stderr, queue))
}
