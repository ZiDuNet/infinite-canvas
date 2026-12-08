package service

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/tigerowo/infinite-canvas/config"
	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/repository"
)

// registrationManagedMessage 上游接管注册后的固定提示。
const registrationManagedMessage = "registration is managed by the upstream service"

// newAPILoginPaths 依次尝试的登录路径，new-api 不同版本分别使用这两个地址。
var newAPILoginPaths = []string{"/api/user/login", "/api/user/auth/login"}

const (
	newAPISelfPath    = "/api/user/self"
	newAPIAdminRole   = 10
	newAPIMaxBodySize = 1 << 20
)

// newAPIHTTPClient 所有 new-api 出站请求共用，固定 5 秒超时，避免上游卡死拖住登录请求。
var newAPIHTTPClient = &http.Client{Timeout: 5 * time.Second}

// RegistrationManagedMessage 返回上游接管注册时的提示文案。
func RegistrationManagedMessage() string {
	return registrationManagedMessage
}

// newAPIResponse new-api 统一响应结构。
type newAPIResponse struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// newAPIUser new-api 用户信息中本系统需要的字段。
type newAPIUser struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	Role        int    `json:"role"`
	Status      int    `json:"status"`
}

type newAPILoginData struct {
	AccessToken          string `json:"access_token"`
	AccessTokenExpiresAt int64  `json:"access_token_expires_at"`
}

// newAPICredential 上游登录态，ExpiresAt 为 0 表示上游未下发过期时间。
type newAPICredential struct {
	AccessToken  string
	RefreshToken string
	ExpiresAt    int64
}

// LoginWithNewAPI 使用上游 new-api 校验用户名密码，并把上游用户映射成本地用户后签发本项目 session。
func LoginWithNewAPI(username string, password string) (model.AuthSession, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return model.AuthSession{}, safeMessageError{message: "用户名和密码不能为空"}
	}
	credential, err := newAPIUpstreamLogin(username, password)
	if err != nil {
		return model.AuthSession{}, err
	}
	profile, err := newAPIProfile(credential.AccessToken)
	if err != nil {
		return model.AuthSession{}, err
	}
	return upsertNewAPIUser(profile, credential)
}

// AdoptNewAPISession 用父窗口传入的 accessToken 换取本项目 session。
//
// newapi 与 embed 共用同一套 new-api 账号体系，因此两个模式都允许这条入口：
// 直接访问时走用户名密码登录，嵌在 iframe 里时由父窗口投递 token 走这里。
// 只有 local（本地账号）模式才拒绝，因为那时根本没有上游账号可比对。
func AdoptNewAPISession(accessToken string) (model.AuthSession, error) {
	if !config.UsesUpstreamAuth() {
		return model.AuthSession{}, safeMessageError{message: "当前未启用账号登录"}
	}
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" {
		return model.AuthSession{}, safeMessageError{message: "缺少 accessToken"}
	}
	profile, err := newAPIProfile(accessToken)
	if err != nil {
		return model.AuthSession{}, err
	}
	return upsertNewAPIUser(profile, newAPICredential{AccessToken: accessToken})
}

// newAPIUpstreamLogin 调用上游登录接口换取 access_token。
func newAPIUpstreamLogin(username string, password string) (newAPICredential, error) {
	body, err := json.Marshal(map[string]string{"username": username, "password": password})
	if err != nil {
		return newAPICredential{}, err
	}
	lastErr := error(safeMessageError{message: "登录失败"})
	for _, path := range newAPILoginPaths {
		var payload newAPIResponse
		status, cookies, err := newAPICall(http.MethodPost, path, body, "", &payload)
		if err != nil {
			return newAPICredential{}, err
		}
		if status == http.StatusNotFound {
			// 路径不被该版本 new-api 支持，换下一个候选路径。
			lastErr = safeMessageError{message: "登录服务不可用"}
			continue
		}
		if !payload.Success {
			return newAPICredential{}, safeMessageError{message: newAPIUpstreamMessage(payload, "用户名或密码错误")}
		}
		var data newAPILoginData
		if len(payload.Data) > 0 {
			_ = json.Unmarshal(payload.Data, &data)
		}
		if strings.TrimSpace(data.AccessToken) == "" {
			return newAPICredential{}, safeMessageError{message: "登录服务返回异常"}
		}
		return newAPICredential{AccessToken: data.AccessToken, RefreshToken: refreshTokenFromCookies(cookies), ExpiresAt: data.AccessTokenExpiresAt}, nil
	}
	return newAPICredential{}, lastErr
}

// newAPIProfile 用 access_token 读取上游用户信息。
func newAPIProfile(accessToken string) (newAPIUser, error) {
	var payload newAPIResponse
	status, _, err := newAPICall(http.MethodGet, newAPISelfPath, nil, accessToken, &payload)
	if err != nil {
		return newAPIUser{}, err
	}
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		return newAPIUser{}, safeMessageError{message: "登录状态无效"}
	}
	if !payload.Success {
		return newAPIUser{}, safeMessageError{message: newAPIUpstreamMessage(payload, "读取用户信息失败")}
	}
	var profile newAPIUser
	if len(payload.Data) > 0 {
		if err := json.Unmarshal(payload.Data, &profile); err != nil {
			return newAPIUser{}, safeMessageError{message: "用户信息解析失败"}
		}
	}
	if profile.ID <= 0 {
		return newAPIUser{}, safeMessageError{message: "用户信息无效"}
	}
	return profile, nil
}

// newAPICall 发起一次带超时的上游请求并解析 JSON 响应，返回 HTTP 状态码。
func newAPICall(method string, path string, body []byte, accessToken string, payload *newAPIResponse) (int, []*http.Cookie, error) {
	url := config.Cfg.NewAPIBaseURL + path
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		return 0, nil, safeMessageError{message: "鉴权地址无效"}
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if strings.TrimSpace(accessToken) != "" {
		req.Header.Set("Authorization", "Bearer "+accessToken)
	}
	resp, err := newAPIHTTPClient.Do(req)
	if err != nil {
		return 0, nil, newAPITransportError(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, newAPIMaxBodySize))
	if err != nil {
		return resp.StatusCode, nil, newAPITransportError(err)
	}
	if err := json.Unmarshal(data, payload); err != nil {
		if resp.StatusCode == http.StatusNotFound {
			return resp.StatusCode, resp.Cookies(), nil
		}
		return resp.StatusCode, resp.Cookies(), safeMessageError{message: "鉴权服务返回异常"}
	}
	return resp.StatusCode, resp.Cookies(), nil
}

// newAPITransportError 把网络错误转成明确提示，避免上层 panic 或泄漏内部细节。
func newAPITransportError(err error) error {
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return safeMessageError{message: "鉴权服务响应超时"}
	}
	return safeMessageError{message: "无法连接鉴权服务"}
}

func newAPIUpstreamMessage(payload newAPIResponse, fallback string) string {
	if message := strings.TrimSpace(payload.Message); message != "" {
		return message
	}
	return fallback
}

// upsertNewAPIUser 按外部 ID 在本地用户表 upsert 映射用户，保存上游凭据后签发本项目 JWT。
func upsertNewAPIUser(profile newAPIUser, credential newAPICredential) (model.AuthSession, error) {
	// new-api 用户状态 2 表示已禁用，直接拒绝登录。
	if profile.Status == 2 {
		return model.AuthSession{}, safeMessageError{message: "账号已被禁用"}
	}
	externalID := strconv.FormatInt(profile.ID, 10)
	username := strings.TrimSpace(profile.Username)
	if username == "" {
		username = "newapi-" + externalID
	}
	user, ok, err := repository.GetUserByExternalID(externalID)
	if err != nil {
		return model.AuthSession{}, err
	}
	if !ok {
		user = model.User{
			ID:         newID("user"),
			Username:   newAPIUsername(username, externalID),
			ExternalID: externalID,
			Role:       model.UserRoleUser,
			Status:     model.UserStatusActive,
			CreatedAt:  now(),
		}
	} else if user.Status == model.UserStatusBan {
		return model.AuthSession{}, safeMessageError{message: "账号已被禁用"}
	}
	// 上游是身份来源：同步展示字段，上游管理员在本项目同样具备管理员权限。
	// 只在升级方向调整角色，已手工授予的本地管理员不会被上游普通账号降级。
	user.DisplayName = firstNonEmpty(profile.DisplayName, user.DisplayName, profile.Username)
	user.Email = firstNonEmpty(profile.Email, user.Email)
	if profile.Role >= newAPIAdminRole {
		user.Role = model.UserRoleAdmin
	}
	user.LastLoginAt = now()
	user.UpdatedAt = now()
	user, err = repository.SaveUser(user)
	if err != nil {
		return model.AuthSession{}, err
	}
	if err := saveUpstreamCredential(user.ID, credential); err != nil {
		return model.AuthSession{}, err
	}
	return newSession(user)
}

// saveUpstreamCredential 保存上游 access_token，供 /api/newapi/* 代理路由调用上游使用。
func saveUpstreamCredential(userID string, credential newAPICredential) error {
	accessToken := strings.TrimSpace(credential.AccessToken)
	if accessToken == "" {
		return nil
	}
	expiresAt := ""
	if credential.ExpiresAt > 0 {
		expiresAt = time.Unix(credential.ExpiresAt, 0).Format(time.RFC3339)
	}
	timestamp := now()
	_, err := repository.SaveUserUpstreamToken(model.UserUpstreamToken{
		UserID:       userID,
		AccessToken:  accessToken,
		RefreshToken: strings.TrimSpace(credential.RefreshToken),
		ExpiresAt:    expiresAt,
		ObtainedAt:   timestamp,
		UpdatedAt:    timestamp,
	})
	return err
}

// newAPIUsername 保证映射用户的本地用户名唯一，冲突时追加外部 ID。
func newAPIUsername(base string, externalID string) string {
	candidates := []string{base, base + "-" + externalID}
	for index := 2; index < 5; index++ {
		candidates = append(candidates, base+"-"+externalID+"-"+strconv.Itoa(index))
	}
	for _, candidate := range candidates {
		if _, ok, err := repository.GetUserByUsername(candidate); err != nil || !ok {
			return candidate
		}
	}
	return base + "-" + externalID + "-" + strings.TrimPrefix(newID(""), "-")
}

// newAPIRefreshCookieName 是 new-api 存放刷新令牌的 cookie 名。
const newAPIRefreshCookieName = "new_api_refresh"

// refreshTokenFromCookies 从登录响应的 Set-Cookie 里取出刷新令牌。
//
// new-api 不把 refresh token 放进响应体（json:"-"），只写 cookie；
// 本项目后端直连上游，可以自己读 Set-Cookie 保存下来，用于过期后静默续期。
func refreshTokenFromCookies(cookies []*http.Cookie) string {
	for _, cookie := range cookies {
		if cookie.Name == newAPIRefreshCookieName && strings.TrimSpace(cookie.Value) != "" {
			return strings.TrimSpace(cookie.Value)
		}
	}
	return ""
}

// refreshUpstreamAccessToken 用保存的刷新令牌换一个新的 access token。
//
// new-api 的 access token 只有 15 分钟，但刷新令牌是长期的。本项目后端在
// 登录时已经把它从 Set-Cookie 里存了下来，这里自己带 Cookie 头去续期，
// 不依赖浏览器，也不需要改上游。
func refreshUpstreamAccessToken(userID string) (string, error) {
	credential, ok, err := repository.GetUserUpstreamToken(userID)
	if err != nil {
		return "", err
	}
	if !ok || strings.TrimSpace(credential.RefreshToken) == "" {
		return "", safeMessageError{message: "登录状态已失效，请重新登录"}
	}

	request, err := http.NewRequest(http.MethodPost, config.Cfg.NewAPIBaseURL+"/api/user/auth/refresh", nil)
	if err != nil {
		return "", safeMessageError{message: "鉴权地址无效"}
	}
	request.Header.Set("Accept", "application/json")
	request.AddCookie(&http.Cookie{Name: newAPIRefreshCookieName, Value: credential.RefreshToken})

	response, err := newAPIHTTPClient.Do(request)
	if err != nil {
		return "", newAPITransportError(err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, newAPIMaxBodySize))
	if err != nil {
		return "", newAPITransportError(err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", safeMessageError{message: "登录状态已失效，请重新登录"}
	}

	var payload newAPIResponse
	if err := json.Unmarshal(body, &payload); err != nil || !payload.Success {
		return "", safeMessageError{message: "登录状态已失效，请重新登录"}
	}
	var data newAPILoginData
	if len(payload.Data) > 0 {
		_ = json.Unmarshal(payload.Data, &data)
	}
	accessToken := strings.TrimSpace(data.AccessToken)
	if accessToken == "" {
		return "", safeMessageError{message: "登录状态已失效，请重新登录"}
	}

	// 刷新响应可能轮换刷新令牌，能拿到就一并更新。
	nextRefresh := refreshTokenFromCookies(response.Cookies())
	if nextRefresh == "" {
		nextRefresh = credential.RefreshToken
	}
	_ = saveUpstreamCredential(userID, newAPICredential{AccessToken: accessToken, RefreshToken: nextRefresh, ExpiresAt: data.AccessTokenExpiresAt})
	return accessToken, nil
}
