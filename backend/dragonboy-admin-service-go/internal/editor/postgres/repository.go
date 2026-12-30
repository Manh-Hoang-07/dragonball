// Package postgres implement editor.Repository bằng GORM + PostgreSQL.
// Schema khớp dump pg_2026-09-17: bảng public.posts (id serial PK,
// create_at/update_at timestamp default now()).
package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/DANG-PH/admin-service-go/internal/editor"

	"gorm.io/gorm"
)

// PostModel là DB representation, chỉ sống trong package postgres.
type PostModel struct {
	ID             int32     `gorm:"primaryKey;autoIncrement;column:id"`
	Title          string    `gorm:"column:title;not null"`
	UrlAnh         string    `gorm:"column:image_url;not null"`
	Content        string    `gorm:"column:content;type:text;not null"`
	EditorID       int32     `gorm:"column:editor_id;not null"`
	EditorRealname string    `gorm:"column:editor_realname;not null"`
	Status         string    `gorm:"column:status;default:'ACTIVE';not null"`
	CreatedAt      time.Time `gorm:"column:created_at;autoCreateTime;not null"`
	UpdatedAt      time.Time `gorm:"column:updated_at;autoUpdateTime;not null"`
}

func (PostModel) TableName() string { return "posts" }

type Repository struct {
	db *gorm.DB
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&PostModel{})
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func toModel(p *editor.Post) PostModel {
	return PostModel{
		ID: p.ID, Title: p.Title, UrlAnh: p.ImageURL, Content: p.Content,
		EditorID: p.EditorID, EditorRealname: p.EditorRealname, Status: p.Status,
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}

func toDomain(m PostModel) editor.Post {
	return editor.Post{
		ID: m.ID, Title: m.Title, ImageURL: m.UrlAnh, Content: m.Content,
		EditorID: m.EditorID, EditorRealname: m.EditorRealname, Status: m.Status,
		CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
	}
}

func (r *Repository) Create(ctx context.Context, p *editor.Post) error {
	m := toModel(p)
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}
	d := toDomain(m)
	*p = d
	return nil
}

func (r *Repository) FindByID(ctx context.Context, id int32) (*editor.Post, error) {
	var m PostModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d := toDomain(m)
	return &d, nil
}

func (r *Repository) FindActive(ctx context.Context) ([]*editor.Post, error) {
	var ms []PostModel
	if err := r.db.WithContext(ctx).Where("status = ?", "ACTIVE").Find(&ms).Error; err != nil {
		return nil, err
	}
	return mapDomains(ms), nil
}

func (r *Repository) FindByEditor(ctx context.Context, editorID int32) ([]*editor.Post, error) {
	var ms []PostModel
	if err := r.db.WithContext(ctx).Where("editor_id = ?", editorID).Find(&ms).Error; err != nil {
		return nil, err
	}
	return mapDomains(ms), nil
}

func (r *Repository) Update(ctx context.Context, p *editor.Post) error {
	m := toModel(p)
	if err := r.db.WithContext(ctx).Save(&m).Error; err != nil {
		return err
	}
	d := toDomain(m)
	*p = d
	return nil
}

func (r *Repository) Delete(ctx context.Context, id int32) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&PostModel{}).Error
}

func mapDomains(ms []PostModel) []*editor.Post {
	out := make([]*editor.Post, 0, len(ms))
	for _, m := range ms {
		d := toDomain(m)
		out = append(out, &d)
	}
	return out
}
