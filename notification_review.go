package main

import (
	"context"
	"crypto/rand"
	"slices"
	"sync"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"opsbox/internal/api"
)

type NotificationReview struct {
	Key        string `json:"key"`
	Operation  string `json:"operation"`
	Connection string `json:"connection"`
	Details    string `json:"details"`
	ID         int64  `json:"id"`
}

type notificationReviews struct {
	mu    sync.Mutex
	items []NotificationReview
}

func (app *App) NotificationReview() *NotificationReview {
	app.reviews.mu.Lock()
	defer app.reviews.mu.Unlock()
	if len(app.reviews.items) == 0 {
		return nil
	}
	first := app.reviews.items[0]
	return &first
}

func (app *App) reviewNotification(ctx context.Context, review api.Approval) bool {
	item := NotificationReview{Key: rand.Text(), Operation: review.Operation, Connection: review.ConnectionName, Details: review.Details, ID: review.ID}
	answer := make(chan bool, 1)
	stop := wailsruntime.EventsOnce(app.ctx, "opsbox:review:"+item.Key, func(args ...any) {
		answer <- len(args) == 1 && args[0] == true
	})
	defer stop()
	app.reviews.mu.Lock()
	app.reviews.items = append(app.reviews.items, item)
	app.reviews.mu.Unlock()
	app.showWindow(app.ctx)
	wailsruntime.EventsEmit(app.ctx, "opsbox:review")
	defer func() {
		app.reviews.mu.Lock()
		app.reviews.items = slices.DeleteFunc(app.reviews.items, func(entry NotificationReview) bool { return entry.Key == item.Key })
		app.reviews.mu.Unlock()
		wailsruntime.EventsEmit(app.ctx, "opsbox:review")
	}()
	select {
	case accepted := <-answer:
		return accepted && ctx.Err() == nil
	case <-ctx.Done():
		return false
	}
}
