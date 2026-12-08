package service

import (
	"strings"
	"time"

	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/repository"
)

// ListPrompts 供管理员使用，不做展示范围限制。
func ListPrompts(q model.Query) (model.PromptList, error) {
	return listPrompts(q)
}

// ListPublicPrompts 供用户端使用，按后台配置的展示范围过滤来源。
//
// 带关键词搜索时不过滤，保证「搜索可查全部」；
// 展示范围为 none 时返回空结果，前端也会隐藏入口。
func ListPublicPrompts(q model.Query) (model.PromptList, error) {
	mode := PromptDisplayMode()
	if mode != model.PromptsDisplayAll && strings.TrimSpace(q.Keyword) == "" {
		switch mode {
		case model.PromptsDisplayManual:
			q.Source = model.PromptSourceManual
		case model.PromptsDisplaySync:
			q.Source = model.PromptSourceSync
		case model.PromptsDisplayNone:
			q.Source = "__hidden__"
		}
	}
	return listPrompts(q)
}

func listPrompts(q model.Query) (model.PromptList, error) {
	items, total, err := repository.ListPrompts(q)
	if err != nil {
		return model.PromptList{}, err
	}
	tags, err := repository.ListPromptTags(q)
	if err != nil {
		return model.PromptList{}, err
	}
	categories := promptCategoryCodes(ListPromptCategories())
	// 填充行业分类，列表页直接可用，前端不再逐条请求。
	ids := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	industryMap := repository.PromptIndustriesByPromptIDs(ids)
	for i := range items {
		items[i].Industries = industryMap[items[i].ID]
	}
	return model.PromptList{Items: items, Tags: tags, Categories: categories, Total: int(total)}, nil
}

func ListPromptCategories() []model.PromptCategory {
	categories, _ := repository.ListPromptCategories()
	return categories
}

func SavePrompt(item model.Prompt) (model.Prompt, error) {
	now := time.Now().Format(time.RFC3339)
	if item.Category == "" {
		item.Category = repository.PromptCategories()[0].Category
	}
	if item.ID == "" {
		item.ID = newID(item.Category)
		item.CreatedAt = now
		// 后台新建的都是手动内容，排序靠前、删除时一并清 OSS。
		item.Source = model.PromptSourceManual
	}
	item.UpdatedAt = now
	category, ok := repository.PromptCategoryByCode(item.Category)
	if !ok {
		category = repository.PromptCategories()[0]
		item.Category = category.Category
	}
	item.GithubURL = ""
	return repository.SavePrompt(item)
}

func DeletePrompt(id string) error {
	item, ok, err := repository.GetPrompt(id)
	if err != nil {
		return err
	}
	if ok {
		deletePromptCoverObject(item)
	}
	return repository.DeletePrompt(id)
}

func DeletePrompts(ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	for _, id := range ids {
		item, ok, err := repository.GetPrompt(id)
		if err != nil {
			return err
		}
		if ok {
			deletePromptCoverObject(item)
		}
	}
	return repository.DeletePrompts(ids)
}

func promptCategoryCodes(items []model.PromptCategory) []string {
	codes := []string{}
	for _, item := range items {
		if item.Category != "" {
			codes = append(codes, item.Category)
		}
	}
	return codes
}

// SavePromptDisplayMode 保存提示词库的用户端展示范围。
func SavePromptDisplayMode(mode string) error {
	normalized := normalizePromptDisplayMode(mode)
	settings, err := repository.GetSettings()
	if err != nil {
		return err
	}
	settings.Private.Prompts.DisplayMode = normalized
	_, err = repository.SaveSettings(settings, now())
	return err
}
