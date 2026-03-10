package repository

import (
	"github.com/bluore/blog-backend/internal/model"
	"gorm.io/gorm"
)

type ClipboardRepository struct {
	db *gorm.DB
}

func NewClipboardRepository(db *gorm.DB) *ClipboardRepository {
	return &ClipboardRepository{db: db}
}

func (r *ClipboardRepository) Create(item *model.ClipboardItem) error {
	return r.db.Create(item).Error
}

func (r *ClipboardRepository) FindBySeed(seed string, limit, offset int) ([]model.ClipboardItem, int64, error) {
	var items []model.ClipboardItem
	var total int64

	query := r.db.Model(&model.ClipboardItem{}).Where("seed = ?", seed)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&items).Error; err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (r *ClipboardRepository) FindByID(id string) (*model.ClipboardItem, error) {
	var item model.ClipboardItem
	if err := r.db.Where("id = ?", id).First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *ClipboardRepository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&model.ClipboardItem{}).Error
}

func (r *ClipboardRepository) AutoMigrate() error {
	return r.db.AutoMigrate(&model.ClipboardItem{})
}
