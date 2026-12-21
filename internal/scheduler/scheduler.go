package scheduler

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/kyawpaingzaw2021/GoAds/internal/config"
)

var (
	mu       sync.Mutex
	active   bool
	current  int
	ticker   *time.Ticker
	stopCh   chan struct{}
	runCtx   context.Context
)

type Status struct {
	Active   bool
	Interval int // current active interval (0 if inactive)
	Config   int // last configured interval
}

// Start — begins scheduler with given interval (1-4 hours) and callback
func Start(ctx context.Context, hours int, cb func()) error {
	if hours < 1 || hours > 4 {
		return fmt.Errorf("1-4h အတွင်းသာ")
	}

	mu.Lock()
	// Stop existing
	if active {
		close(stopCh)
		if ticker != nil {
			ticker.Stop()
		}
	}

	ticker = time.NewTicker(time.Duration(hours) * time.Hour)
	stopCh = make(chan struct{})
	active = true
	current = hours
	runCtx = ctx

	localStopCh := stopCh
	localTicker := ticker
	localCtx := ctx

	// Save to config
	cfg := config.Get()
	cfg.Schedule.Enabled = true
	cfg.Schedule.Interval = hours
	_ = config.Save(cfg)

	mu.Unlock()

	// Start goroutine
	go func() {
		defer localTicker.Stop()
		log.Printf("scheduler: started (%dh interval)", hours)
		for {
			select {
			case <-localTicker.C:
				log.Printf("scheduler: auto-run triggered (%dh)", hours)
				if cb != nil {
					cb()
				}
			case <-localStopCh:
				log.Printf("scheduler: stopped (stopCh)")
				return
			case <-localCtx.Done():
				log.Printf("scheduler: stopped (ctx cancelled)")
				mu.Lock()
				if current == hours {
					active = false
					current = 0
				}
				mu.Unlock()
				return
			}
		}
	}()

	return nil
}

// Stop — stops the scheduler
func Stop() error {
	mu.Lock()
	defer mu.Unlock()

	if active {
		close(stopCh)
		if ticker != nil {
			ticker.Stop()
		}
	}
	active = false
	current = 0

	cfg := config.Get()
	cfg.Schedule.Enabled = false
	_ = config.Save(cfg)

	return nil
}

// GetStatus — current scheduler state
func GetStatus() Status {
	mu.Lock()
	defer mu.Unlock()

	cfg := config.Get()
	return Status{
		Active:   active,
		Interval: current,
		Config:   cfg.Schedule.Interval,
	}
}

// Restore — on bot start, resume schedule if enabled in config
func Restore(ctx context.Context, cb func()) error {
	cfg := config.Get()
	if !cfg.Schedule.Enabled || cfg.Schedule.Interval < 1 || cfg.Schedule.Interval > 4 {
		return nil
	}
	return Start(ctx, cfg.Schedule.Interval, cb)
}
