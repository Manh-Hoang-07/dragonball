package editor

import "time"

// Post là domain model — không có DB tag, không biết gì về GORM/proto.
// Mirror @Entity('posts') (editor.entity.ts).
type Post struct {
	ID             int32
	Title          string
	ImageURL       string
	Content        string
	EditorID       int32
	EditorRealname string
	Status         string // ACTIVE hoặc LOCKED
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
