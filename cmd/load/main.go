package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
)

const (
	workers           = 50
	requestsPerWorker = 20
)

func main() {
	var wg sync.WaitGroup
	var failed atomic.Int64

	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range requestsPerWorker {
				body := fmt.Sprintf(`{"key":"k%d-%d","value":"v"}`, i, j)
				resp, err := http.Post("http://localhost:8080/data", "application/json", strings.NewReader(body))
				if err != nil {
					failed.Add(1)
					continue
				}
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				if resp.StatusCode != http.StatusCreated {
					failed.Add(1)
				}
			}
		}()
	}
	wg.Wait()
	log.Printf("sent=%d failed=%d", workers*requestsPerWorker, failed.Load())

	resp, err := http.Get("http://localhost:8080/stats")
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("server reports: %s", out)
}
