package handler

import (
	"encoding/json"
	"net/http"

	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/service"
)

// Banners 返回首页轮播图。
func Banners(w http.ResponseWriter, r *http.Request) {
	items, err := service.ListPublicBanners()
	if err != nil {
		FailError(w, err)
		return
	}
	OK(w, items)
}

// AdminBanners 返回全部轮播图。
func AdminBanners(w http.ResponseWriter, r *http.Request) {
	items, err := service.ListAdminBanners()
	if err != nil {
		FailError(w, err)
		return
	}
	OK(w, items)
}

// AdminReplaceBanners 整批替换轮播图。
func AdminReplaceBanners(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Items []model.Banner `json:"items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		Fail(w, "轮播图内容格式错误")
		return
	}
	items, err := service.ReplaceBanners(request.Items)
	if err != nil {
		FailError(w, err)
		return
	}
	OK(w, items)
}
