package repository

import (
	"github.com/tigerowo/infinite-canvas/model"
)

// UserProductSummary 是按用户聚合的产物统计，供后台查看。
type UserProductSummary struct {
	UserID       string `json:"userId"`
	Username     string `json:"username"`
	ImageCount   int64  `json:"imageCount"`
	VideoCount   int64  `json:"videoCount"`
	CanvasCount  int64  `json:"canvasCount"`
	LastActiveAt string `json:"lastActiveAt"`
}

// ListUserProductSummaries 聚合每个用户的图片、视频与画布数量。
func ListUserProductSummaries() ([]UserProductSummary, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}

	summaries := map[string]*UserProductSummary{}
	ensure := func(userID string) *UserProductSummary {
		if summary, ok := summaries[userID]; ok {
			return summary
		}
		summary := &UserProductSummary{UserID: userID}
		summaries[userID] = summary
		return summary
	}

	var imageRows []struct {
		UserID string
		Count  int64
		Latest string
	}
	if err := db.Model(&model.ImageGenerationLog{}).
		Select("user_id, COUNT(*) AS count, MAX(created_at) AS latest").
		Where("deleted_at = ''").
		Group("user_id").
		Scan(&imageRows).Error; err != nil {
		return nil, err
	}
	for _, row := range imageRows {
		summary := ensure(row.UserID)
		summary.ImageCount = row.Count
		if row.Latest > summary.LastActiveAt {
			summary.LastActiveAt = row.Latest
		}
	}

	var videoRows []struct {
		UserID string
		Count  int64
		Latest string
	}
	if err := db.Model(&model.VideoGenerationLog{}).
		Select("user_id, COUNT(*) AS count, MAX(created_at) AS latest").
		Where("deleted_at = ''").
		Group("user_id").
		Scan(&videoRows).Error; err != nil {
		return nil, err
	}
	for _, row := range videoRows {
		summary := ensure(row.UserID)
		summary.VideoCount = row.Count
		if row.Latest > summary.LastActiveAt {
			summary.LastActiveAt = row.Latest
		}
	}

	var canvasRows []struct {
		UserID string
		Count  int64
		Latest string
	}
	if err := db.Model(&model.CanvasProject{}).
		Select("user_id, COUNT(*) AS count, MAX(updated_at) AS latest").
		Where("deleted_at = ''").
		Group("user_id").
		Scan(&canvasRows).Error; err != nil {
		return nil, err
	}
	for _, row := range canvasRows {
		summary := ensure(row.UserID)
		summary.CanvasCount = row.Count
		if row.Latest > summary.LastActiveAt {
			summary.LastActiveAt = row.Latest
		}
	}

	result := make([]UserProductSummary, 0, len(summaries))
	for _, summary := range summaries {
		result = append(result, *summary)
	}

	// 补上用户名，前端不必再逐个查用户表。
	if len(result) > 0 {
		ids := make([]string, 0, len(result))
		for _, summary := range result {
			ids = append(ids, summary.UserID)
		}
		var users []model.User
		db.Where("id IN ?", ids).Find(&users)
		names := map[string]string{}
		for _, user := range users {
			names[user.ID] = user.Username
		}
		for index := range result {
			if name, ok := names[result[index].UserID]; ok && name != "" {
				result[index].Username = name
			}
		}
	}

	sortSummaries(result)
	return result, nil
}

// sortSummaries 按最近活跃倒序排列。
func sortSummaries(items []UserProductSummary) {
	for i := 1; i < len(items); i++ {
		for j := i; j > 0 && items[j].LastActiveAt > items[j-1].LastActiveAt; j-- {
			items[j], items[j-1] = items[j-1], items[j]
		}
	}
}

// ListUserImageProducts 返回某用户的图片生成记录（原始 payload）。
func ListUserImageProducts(userID string, limit int) ([]model.ImageGenerationLog, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}
	var logs []model.ImageGenerationLog
	err = db.Where("user_id = ? AND deleted_at = ''", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&logs).Error
	return logs, err
}

// ListUserVideoProducts 返回某用户的视频生成记录（原始 payload）。
func ListUserVideoProducts(userID string, limit int) ([]model.VideoGenerationLog, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}
	var logs []model.VideoGenerationLog
	err = db.Where("user_id = ? AND deleted_at = ''", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&logs).Error
	return logs, err
}

// ListUserCanvasProjectSummaries 返回某用户的画布项目摘要（不含完整 projectData）。
func ListUserCanvasProjectSummaries(userID string, limit int) ([]model.CanvasProject, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}
	var projects []model.CanvasProject
	err = db.Select("id, user_id, created_at, updated_at").
		Where("user_id = ? AND deleted_at = ''", userID).
		Order("updated_at DESC").
		Limit(limit).
		Find(&projects).Error
	return projects, err
}
