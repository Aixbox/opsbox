package main

import "sync"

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
