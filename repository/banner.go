package repository

import (
	"github.com/tigerowo/infinite-canvas/model"
	"gorm.io/gorm"
)

// ListBanners 返回轮播图列表，按排序值升序。
func ListBanners(onlyEnabled bool) ([]model.Banner, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}
	tx := db.Model(&model.Banner{})
	if onlyEnabled {
		tx = tx.Where("enabled = ?", true)
	}
	var items []model.Banner
	if err := tx.Order("sort asc, created_at asc").Find(&items).Error; err != nil {
		return nil, err
	}
	if items == nil {
		items = []model.Banner{}
	}
	return items, nil
}

// ReplaceBanners 整批替换轮播图，传入顺序即排序顺序。
func ReplaceBanners(items []model.Banner) error {
	db, err := DB()
	if err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("1 = 1").Delete(&model.Banner{}).Error; err != nil {
			return err
		}
		if len(items) == 0 {
			return nil
		}
		return tx.Create(&items).Error
	})
}
