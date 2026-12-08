package service

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/tigerowo/infinite-canvas/repository"
)

// upstreamStatusError 携带 HTTP 状态码的业务错误，handler 据此返回 401、400 等状态。
type upstreamStatusError struct {
	status  int
	message string
}

func (err upstreamStatusError) Error() string {
	return err.message
}

func (err upstreamStatusError) SafeMessage() string {
	return err.message
}

func (err upstreamStatusError) StatusCode() int {
	return err.status
}

// NewAPIToken 代理返回给前端的最小密钥信息，MaskedKey 一定是脱敏值。
type NewAPIToken struct {
	ID        any    `json:"id"`
	Name      string `json:"name"`
	MaskedKey string `json:"maskedKey"`
}

// NewAPITokenList 用本地用户保存的上游凭据读取 new-api 密钥列表。
func NewAPITokenList(userID string) ([]NewAPIToken, error) {
	data, err := newAPIProxyCall(userID, http.MethodGet, "/api/token/?p=0&size=100")
	if err != nil {
		return nil, err
	}
	return parseNewAPITokens(data), nil
}

// NewAPITokenKey 用本地用户保存的上游凭据读取 new-api 密钥完整 key。
func NewAPITokenKey(userID string, tokenID string) (string, error) {
	tokenID = strings.TrimSpace(tokenID)
	if id, err := strconv.ParseInt(tokenID, 10, 64); err != nil || id <= 0 {
		return "", upstreamStatusError{status: http.StatusBadRequest, message: "密钥 ID 无效"}
	}
	data, err := newAPIProxyCall(userID, http.MethodPost, "/api/token/"+tokenID+"/key")
	if err != nil {
		return "", err
	}
	key := decodeNewAPIKey(data)
	if key == "" {
		return "", upstreamStatusError{status: http.StatusBadGateway, message: "未返回完整密钥"}
	}
	return key, nil
}

// newAPIProxyCall 用本地保存的上游凭据代理一次上游请求，返回上游 data 原文。
// ValidateUpstreamSession 用保存的上游凭据探活。
//
// 嵌入场景下主站退出登录不会主动通知每一帧，页面刷新时靠这个接口判断
// 上游会话是否还有效；上游返回 401/403 时会顺带清掉本地凭据。
func ValidateUpstreamSession(userID string) error {
	_, err := newAPIProxyCall(userID, http.MethodGet, "/api/user/self")
	return err
}

func newAPIProxyCall(userID string, method string, path string) (json.RawMessage, error) {
	credential, ok, err := repository.GetUserUpstreamToken(userID)
	if err != nil {
		return nil, err
	}
	if !ok || strings.TrimSpace(credential.AccessToken) == "" {
		return nil, upstreamStatusError{status: http.StatusUnauthorized, message: "登录状态已失效，请重新登录"}
	}
	if upstreamTokenExpired(credential.ExpiresAt) {
		_ = repository.DeleteUserUpstreamToken(userID)
		return nil, upstreamStatusError{status: http.StatusUnauthorized, message: "登录状态已过期，请重新登录"}
	}
	var body []byte
	if method != http.MethodGet {
		body = []byte("{}")
	}
	var payload newAPIResponse
	status, _, err := newAPICall(method, path, body, credential.AccessToken, &payload)
	if err != nil {
		return nil, err
	}
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		// access token 只有 15 分钟，先用刷新令牌静默续期并重试一次；
		// 刷新也失败才认为登录态真的失效。
		refreshed, refreshErr := refreshUpstreamAccessToken(userID)
		if refreshErr == nil && refreshed != "" {
			payload = newAPIResponse{}
			status, _, err = newAPICall(method, path, body, refreshed, &payload)
			if err != nil {
				return nil, err
			}
		}
	}
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		// 凭据确实无效，本地作废，让前端提示重新登录。
		_ = repository.DeleteUserUpstreamToken(userID)
		return nil, upstreamStatusError{status: http.StatusUnauthorized, message: "登录状态已失效，请重新登录"}
	}
	if !payload.Success {
		return nil, upstreamStatusError{status: http.StatusBadGateway, message: newAPIUpstreamMessage(payload, "读取 new-api 密钥失败")}
	}
	return payload.Data, nil
}

func upstreamTokenExpired(expiresAt string) bool {
	expiresAt = strings.TrimSpace(expiresAt)
	if expiresAt == "" {
		// 上游未下发过期时间时不做本地判断，以上游返回 401 为准。
		return false
	}
	deadline, err := time.Parse(time.RFC3339, expiresAt)
	if err != nil {
		return false
	}
	return time.Now().After(deadline)
}

// newAPIRawToken new-api 密钥列表条目，id 可能是数字或字符串。
type newAPIRawToken struct {
	ID   any    `json:"id"`
	Name string `json:"name"`
	Key  string `json:"key"`
}

// parseNewAPITokens 兼容 new-api 直接返回数组和 { items: [...] } 两种列表结构。
func parseNewAPITokens(data json.RawMessage) []NewAPIToken {
	raw := make([]newAPIRawToken, 0)
	if len(data) > 0 {
		if err := json.Unmarshal(data, &raw); err != nil {
			var wrapper struct {
				Items []newAPIRawToken `json:"items"`
			}
			if json.Unmarshal(data, &wrapper) == nil {
				raw = wrapper.Items
			}
		}
	}
	tokens := make([]NewAPIToken, 0, len(raw))
	for _, item := range raw {
		if item.ID == nil {
			continue
		}
		tokens = append(tokens, NewAPIToken{ID: item.ID, Name: strings.TrimSpace(item.Name), MaskedKey: maskNewAPIKey(item.Key)})
	}
	return tokens
}

// decodeNewAPIKey 兼容上游把完整 key 放在字符串或 { key } 对象里两种返回。
func decodeNewAPIKey(data json.RawMessage) string {
	var key string
	if json.Unmarshal(data, &key) == nil {
		return strings.TrimSpace(key)
	}
	var payload struct {
		Key string `json:"key"`
	}
	if json.Unmarshal(data, &payload) == nil {
		return strings.TrimSpace(payload.Key)
	}
	return ""
}

// maskNewAPIKey 上游已脱敏时原样保留，返回完整 key 时补脱敏，避免列表接口泄漏密钥。
func maskNewAPIKey(key string) string {
	key = strings.TrimSpace(key)
	if key == "" {
		return ""
	}
	if strings.Contains(key, "*") {
		return key
	}
	if len(key) <= 10 {
		return key[:2] + "****"
	}
	return key[:6] + "****" + key[len(key)-4:]
}
