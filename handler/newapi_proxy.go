package handler

import (
	"net/http"

	"github.com/tigerowo/infinite-canvas/service"
)

type newAPITokenListData struct {
	Items []service.NewAPIToken `json:"items"`
}

type newAPITokenKeyData struct {
	Key string `json:"key"`
}

// NewAPITokens 用本地登录态对应的上游凭据代理读取 new-api 密钥列表。
func NewAPITokens(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUserID(r)
	if !ok {
		FailWithStatus(w, http.StatusUnauthorized, "登录状态无效")
		return
	}
	tokens, err := service.NewAPITokenList(userID)
	if err != nil {
		FailError(w, err)
		return
	}
	OK(w, newAPITokenListData{Items: tokens})
}

// NewAPITokenKey 用本地登录态对应的上游凭据代理读取指定密钥的完整 key。
func NewAPITokenKey(w http.ResponseWriter, r *http.Request, id string) {
	userID, ok := currentUserID(r)
	if !ok {
		FailWithStatus(w, http.StatusUnauthorized, "登录状态无效")
		return
	}
	key, err := service.NewAPITokenKey(userID, id)
	if err != nil {
		FailError(w, err)
		return
	}
	OK(w, newAPITokenKeyData{Key: key})
}

func currentUserID(r *http.Request) (string, bool) {
	user, ok := service.UserFromContext(r.Context())
	if !ok || user.ID == "" {
		return "", false
	}
	return user.ID, true
}

// NewAPIValidate 供前端在页面加载时确认上游会话仍然有效。
func NewAPIValidate(w http.ResponseWriter, r *http.Request) {
	user, ok := service.UserFromContext(r.Context())
	if !ok {
		Fail(w, "未登录或权限不足")
		return
	}
	if err := service.ValidateUpstreamSession(user.ID); err != nil {
		FailError(w, err)
		return
	}
	OK(w, map[string]bool{"valid": true})
}
