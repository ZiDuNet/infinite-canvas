package service

import (
	"errors"
	"strings"

	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/repository"
)

// ListPromptIndustries 返回全部行业分类。
func ListPromptIndustries() []model.PromptIndustry {
	return repository.ListPromptIndustries()
}

// SavePromptIndustry 新建或更新行业分类。
func SavePromptIndustry(item model.PromptIndustry) (model.PromptIndustry, error) {
	item.Name = strings.TrimSpace(item.Name)
	if item.Name == "" {
		return item, errors.New("行业分类名称不能为空")
	}
	return repository.SavePromptIndustry(item)
}

// DeletePromptIndustry 删除行业分类，提示词本身保留。
func DeletePromptIndustry(id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("缺少分类 ID")
	}
	return repository.DeletePromptIndustry(id)
}

// ReplacePromptIndustries 更新某条提示词的行业分类。
func ReplacePromptIndustries(promptID string, industryIDs []string) error {
	if strings.TrimSpace(promptID) == "" {
		return errors.New("缺少提示词 ID")
	}
	return repository.ReplacePromptIndustries(promptID, industryIDs)
}
