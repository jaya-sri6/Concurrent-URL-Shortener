package models

import "time"

type AnalyticsEvent struct {
	ID         string    `json:"id" db:"id"`
	URLID      string    `json:"url_id" db:"url_id"`
	ShortCode  string    `json:"short_code" db:"short_code"`
	VisitorIP  string    `json:"visitor_ip" db:"visitor_ip"`
	UserAgent  string    `json:"user_agent" db:"user_agent"`
	Referrer   string    `json:"referrer" db:"referrer"`
	Country    string    `json:"country" db:"country"`
	Device     string    `json:"device" db:"device"`
	Browser    string    `json:"browser" db:"browser"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}
