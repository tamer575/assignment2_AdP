package worker

import (
	"context"
	"log"
	"time"

	"github.com/tamer575/assignment2/internal/model"
)

func Run(ctx context.Context, interval time.Duration, stats func() model.Stats) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			st := stats()
			log.Printf("requests=%d keys=%d uptime=%ds", st.Requests, st.Keys, st.UptimeSeconds)
		case <-ctx.Done():
			log.Println("worker stopped")
			return
		}
	}
}
