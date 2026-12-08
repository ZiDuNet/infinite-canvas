package service

import (
	"strings"

	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/repository"
)

// ListPublicBanners 返回首页展示的轮播图（仅启用项）。
func ListPublicBanners() ([]model.Banner, error) {
	return repository.ListBanners(true)
}

// ListAdminBanners 返回管理后台可见的全部轮播图。
func ListAdminBanners() ([]model.Banner, error) {
	return repository.ListBanners(false)
}

// ReplaceBanners 整批替换轮播图，按传入顺序重排 sort。
func ReplaceBanners(items []model.Banner) ([]model.Banner, error) {
	existing, err := repository.ListBanners(false)
	if err != nil {
		return nil, err
	}
	createdAt := make(map[string]string, len(existing))
	for _, item := range existing {
		createdAt[item.ID] = item.CreatedAt
	}

	current := now()
	seen := make(map[string]bool, len(items))
	result := make([]model.Banner, 0, len(items))
	for index, item := range items {
		item.ID = strings.TrimSpace(item.ID)
		item.ImageURL = strings.TrimSpace(item.ImageURL)
		item.Title = strings.TrimSpace(item.Title)
		item.Subtitle = strings.TrimSpace(item.Subtitle)
		item.Link = strings.TrimSpace(item.Link)
		if item.ImageURL == "" {
			return nil, safeMessageError{message: "轮播图图片地址不能为空"}
		}
		if item.ID == "" || seen[item.ID] {
			item.ID = newID("banner")
		}
		seen[item.ID] = true
		item.Sort = index
		item.CreatedAt = createdAt[item.ID]
		if item.CreatedAt == "" {
			item.CreatedAt = current
		}
		item.UpdatedAt = current
		result = append(result, item)
	}

	if err := repository.ReplaceBanners(result); err != nil {
		return nil, err
	}
	return result, nil
}
