package service

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/repository"
)

// UserProductDetail 是某个用户的产物明细。
type UserProductDetail struct {
	UserID   string                   `json:"userId"`
	Images   []UserProductImage       `json:"images"`
	Videos   []UserProductVideo       `json:"videos"`
	Canvases []UserProductCanvas      `json:"canvases"`
}

// UserProductImage 是后台展示用的一条图片产物。
type UserProductImage struct {
	ID        string   `json:"id"`
	CreatedAt string   `json:"createdAt"`
	Title     string   `json:"title"`
	Prompt    string   `json:"prompt"`
	Model     string   `json:"model"`
	URLs      []string `json:"urls"`
}

// UserProductVideo 是后台展示用的一条视频产物。
type UserProductVideo struct {
	ID        string   `json:"id"`
	CreatedAt string   `json:"createdAt"`
	Prompt    string   `json:"prompt"`
	Model     string   `json:"model"`
	Status    string   `json:"status"`
	URLs      []string `json:"urls"`
}

// UserProductCanvas 是后台展示用的一个画布项目。
type UserProductCanvas struct {
	ID        string `json:"id"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

const userProductDetailLimit = 200

// ListUserProductSummaries 聚合每个用户的产物数量。
func ListUserProductSummaries() ([]repository.UserProductSummary, error) {
	return repository.ListUserProductSummaries()
}

// UserProductDetailByUser 组装某个用户的图片、视频与画布明细。
func UserProductDetailByUser(userID string) (UserProductDetail, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return UserProductDetail{}, errors.New("缺少用户 ID")
	}

	detail := UserProductDetail{UserID: userID, Images: []UserProductImage{}, Videos: []UserProductVideo{}, Canvases: []UserProductCanvas{}}

	if logs, err := repository.ListUserImageProducts(userID, userProductDetailLimit); err == nil {
		for _, log := range logs {
			detail.Images = append(detail.Images, buildUserProductImage(log))
		}
	}
	if logs, err := repository.ListUserVideoProducts(userID, userProductDetailLimit); err == nil {
		for _, log := range logs {
			detail.Videos = append(detail.Videos, buildUserProductVideo(log))
		}
	}
	if projects, err := repository.ListUserCanvasProjectSummaries(userID, userProductDetailLimit); err == nil {
		for _, project := range projects {
			detail.Canvases = append(detail.Canvases, UserProductCanvas{ID: project.ID, CreatedAt: project.CreatedAt, UpdatedAt: project.UpdatedAt})
		}
	}
	return detail, nil
}

// ParseProductLimit 解析前端传来的条数限制。
func ParseProductLimit(value string) int {
	if number, err := strconv.Atoi(value); err == nil && number > 0 && number <= userProductDetailLimit {
		return number
	}
	return 50
}

// userProductImagePayload 只取后台展示需要的字段，避免整段 payload 透传。
type userProductImagePayload struct {
	Title  string `json:"title"`
	Prompt string `json:"prompt"`
	Model  string `json:"model"`
	Images []struct {
		DataURL string `json:"dataUrl"`
		URL     string `json:"url"`
	} `json:"images"`
}

func buildUserProductImage(log model.ImageGenerationLog) UserProductImage {
	item := UserProductImage{ID: log.ID, CreatedAt: log.CreatedAt, URLs: []string{}}
	var payload userProductImagePayload
	if err := json.Unmarshal([]byte(log.PayloadJSON), &payload); err != nil {
		return item
	}
	item.Title = payload.Title
	item.Prompt = payload.Prompt
	item.Model = payload.Model
	for _, image := range payload.Images {
		if url := firstNonEmpty(image.DataURL, image.URL); url != "" {
			item.URLs = append(item.URLs, url)
		}
	}
	return item
}

// userProductVideoPayload 同上，视频地址在 video.url。
type userProductVideoPayload struct {
	Prompt string `json:"prompt"`
	Model  string `json:"model"`
	Status string `json:"status"`
	Video  struct {
		URL     string `json:"url"`
		DataURL string `json:"dataUrl"`
	} `json:"video"`
}

func buildUserProductVideo(log model.VideoGenerationLog) UserProductVideo {
	item := UserProductVideo{ID: log.ID, CreatedAt: log.CreatedAt, Status: log.Status, URLs: []string{}}
	var payload userProductVideoPayload
	if err := json.Unmarshal([]byte(log.PayloadJSON), &payload); err != nil {
		return item
	}
	item.Prompt = payload.Prompt
	item.Model = payload.Model
	if payload.Status != "" {
		item.Status = payload.Status
	}
	if url := firstNonEmpty(payload.Video.URL, payload.Video.DataURL); url != "" {
		item.URLs = append(item.URLs, url)
	}
	return item
}
