package model

// UserUpstreamToken 保存用户在上游 new-api 的 access_token，供后端代理调用上游接口。
// 独立建表而不是挂在 users 表上，避免访问令牌随用户对象出现在管理后台等任何序列化响应里。
type UserUpstreamToken struct {
	UserID      string `json:"userId" gorm:"primaryKey;size:191"`
	AccessToken string `json:"accessToken" gorm:"type:text"`
	// RefreshToken 用于在 access token 过期后静默续期。
	// 只在本项目后端使用，绝不随任何接口下发，因此 json 标记为忽略。
	RefreshToken string `json:"-" gorm:"type:text"`
	ExpiresAt   string `json:"expiresAt" gorm:"size:64"`
	ObtainedAt  string `json:"obtainedAt" gorm:"size:64"`
	UpdatedAt   string `json:"updatedAt" gorm:"size:64"`
}
