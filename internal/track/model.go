package track

import "time"

type Track struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Artist    string    `json:"artist"`
	S3Key     string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}
