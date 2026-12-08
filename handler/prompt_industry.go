package handler

import (
	"encoding/json"
	"net/http"

	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/service"
)

// PromptIndustries 返回全部行业分类，用户端筛选用。
func PromptIndustries(w http.ResponseWriter, r *http.Request) {
	OK(w, service.ListPromptIndustries())
}

// AdminSavePromptIndustry 新建或更新行业分类。
func AdminSavePromptIndustry(w http.ResponseWriter, r *http.Request) {
	var item model.PromptIndustry
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		Fail(w, "分类内容格式错误")
		return
	}
	saved, err := service.SavePromptIndustry(item)
	if err != nil {
		FailError(w, err)
		return
	}
	OK(w, saved)
}

// AdminDeletePromptIndustry 删除行业分类。
func AdminDeletePromptIndustry(w http.ResponseWriter, r *http.Request, id string) {
	if err := service.DeletePromptIndustry(id); err != nil {
		FailError(w, err)
		return
	}
	OK(w, map[string]bool{"deleted": true})
}

// AdminPromptIndustries 后台读取分类列表，与用户端同一份数据。


// AdminSavePromptIndustries 更新某条提示词关联的行业分类。
func AdminSavePromptIndustries(w http.ResponseWriter, r *http.Request) {
	var request struct {
		PromptID    string   `json:"promptId"`
		IndustryIDs []string `json:"industryIds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		Fail(w, "内容格式错误")
		return
	}
	if err := service.ReplacePromptIndustries(request.PromptID, request.IndustryIDs); err != nil {
		FailError(w, err)
		return
	}
	OK(w, map[string]bool{"saved": true})
}

// AdminSavePromptDisplayMode 保存提示词库展示范围。
func AdminSavePromptDisplayMode(w http.ResponseWriter, r *http.Request) {
	var request struct {
		DisplayMode string `json:"displayMode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		Fail(w, "内容格式错误")
		return
	}
	if err := service.SavePromptDisplayMode(request.DisplayMode); err != nil {
		FailError(w, err)
		return
	}
	OK(w, map[string]string{"displayMode": service.PromptDisplayMode()})
}
