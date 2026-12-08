package handler

import (
	"net/http"

	"github.com/tigerowo/infinite-canvas/service"
)

// AdminUserProducts 聚合每个用户的产物数量，用于后台列表。
func AdminUserProducts(w http.ResponseWriter, r *http.Request) {
	items, err := service.ListUserProductSummaries()
	if err != nil {
		FailError(w, err)
		return
	}
	OK(w, items)
}

// AdminUserProductDetail 返回某个用户的图片、视频与画布明细。
func AdminUserProductDetail(w http.ResponseWriter, r *http.Request, userID string) {
	detail, err := service.UserProductDetailByUser(userID)
	if err != nil {
		FailError(w, err)
		return
	}
	OK(w, detail)
}
