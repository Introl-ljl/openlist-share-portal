package openlist

import (
	"log"
	"sync"
	"time"
)

type Refresher struct {
	client   *Client
	interval time.Duration
	stopCh   chan struct{}
	wg       sync.WaitGroup
}

func NewRefresher(client *Client, interval time.Duration) *Refresher {
	return &Refresher{
		client:   client,
		interval: interval,
		stopCh:   make(chan struct{}),
	}
}

func (r *Refresher) Start() {
	r.wg.Add(1)
	go r.loop()
}

func (r *Refresher) Stop() {
	close(r.stopCh)
	r.wg.Wait()
}

func (r *Refresher) loop() {
	defer r.wg.Done()
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			r.client.credMu.RLock()
			username, passwordHash := r.client.username, r.client.passwordHash
			r.client.credMu.RUnlock()

			if username == "" || passwordHash == "" {
				log.Println("[refresher] no credentials available, skipping JWT refresh")
				continue
			}

			if err := r.client.login(username, passwordHash); err != nil {
				log.Printf("[refresher] JWT refresh failed: %v", err)
			} else {
				log.Println("[refresher] JWT refreshed successfully")
			}
		case <-r.stopCh:
			return
		}
	}
}
