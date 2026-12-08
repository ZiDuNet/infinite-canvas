package repository

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"github.com/tigerowo/infinite-canvas/model"
)

// ListPromptIndustries 返回全部行业分类，按自定义顺序排列。
func ListPromptIndustries() []model.PromptIndustry {
	db, err := DB()
	if err != nil {
		return nil
	}
	var items []model.PromptIndustry
	db.Order("sort ASC, name ASC").Find(&items)
	if items == nil {
		items = []model.PromptIndustry{}
	}
	return items
}

// SavePromptIndustry 新建或更新一个行业分类。
func SavePromptIndustry(item model.PromptIndustry) (model.PromptIndustry, error) {
	db, err := DB()
	if err != nil {
		return item, err
	}
	if item.ID == "" {
		item.ID = "pi-" + uuid.NewString()
	}
	return item, db.Save(&item).Error
}

// DeletePromptIndustry 删除分类并清掉它的关联，提示词本身保留。
func DeletePromptIndustry(id string) error {
	db, err := DB()
	if err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("industry_id = ?", id).Delete(&model.PromptIndustryLink{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.PromptIndustry{}, "id = ?", id).Error
	})
}

// PromptIndustryIDs 返回某条提示词关联的行业分类。
func PromptIndustryIDs(promptID string) []string {
	db, err := DB()
	if err != nil {
		return []string{}
	}
	var links []model.PromptIndustryLink
	db.Where("prompt_id = ?", promptID).Find(&links)
	ids := make([]string, 0, len(links))
	for _, link := range links {
		ids = append(ids, link.IndustryID)
	}
	return ids
}

// ReplacePromptIndustries 用给定集合整体替换某条提示词的行业分类。
func ReplacePromptIndustries(promptID string, industryIDs []string) error {
	db, err := DB()
	if err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("prompt_id = ?", promptID).Delete(&model.PromptIndustryLink{}).Error; err != nil {
			return err
		}
		seen := map[string]bool{}
		for _, id := range industryIDs {
			if id == "" || seen[id] {
				continue
			}
			seen[id] = true
			link := model.PromptIndustryLink{PromptID: promptID, IndustryID: id}
			if err := tx.Create(&link).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// PromptIndustriesByPromptIDs 批量取行业分类，避免列表页 N+1 查询。
func PromptIndustriesByPromptIDs(promptIDs []string) map[string][]string {
	result := map[string][]string{}
	if len(promptIDs) == 0 {
		return result
	}
	db, err := DB()
	if err != nil {
		return result
	}
	var links []model.PromptIndustryLink
	db.Where("prompt_id IN ?", promptIDs).Find(&links)
	for _, link := range links {
		result[link.PromptID] = append(result[link.PromptID], link.IndustryID)
	}
	return result
}

// PromptIDsByIndustry 返回某个行业分类下的全部提示词 ID。
func PromptIDsByIndustry(industryID string) []string {
	db, err := DB()
	if err != nil {
		return nil
	}
	var links []model.PromptIndustryLink
	db.Where("industry_id = ?", industryID).Find(&links)
	ids := make([]string, 0, len(links))
	for _, link := range links {
		ids = append(ids, link.PromptID)
	}
	return ids
}
