package model

// 提示词来源。同步导入与手动创建分开记，用于排序与删除策略。
const (
	PromptSourceSync   = "sync"   // 从远程仓库同步
	PromptSourceManual = "manual" // 管理员手动创建或转存
)

// Prompt 提示词记录。
type Prompt struct {
	ID       string   `json:"id" gorm:"primaryKey"`
	Title    string   `json:"title" gorm:"size:191"`
	CoverURL string   `json:"coverUrl"`
	Prompt   string   `json:"prompt"`
	Tags     []string `json:"tags" gorm:"serializer:json"`
	// Category 保留原字段名，语义是「同步分组」，仅管理员可见。
	Category string `json:"category" gorm:"index"`
	// Source 区分同步与手动；列表排序时手动项永远靠前。
	Source string `json:"source" gorm:"index;size:16"`
	// AdoptedFrom 记录这条手动副本来自哪个同步项，避免重复转存。
	AdoptedFrom string   `json:"adoptedFrom" gorm:"index;size:191"`
	// Industries 是关联的行业分类 ID，列表接口填充，不落库。
	Industries  []string `json:"industries" gorm:"-"`
	GithubURL   string   `json:"githubUrl" gorm:"-"`
	Preview     string   `json:"preview"`
	CreatedAt   string   `json:"createdAt" gorm:"size:64"`
	UpdatedAt   string   `json:"updatedAt" gorm:"size:64"`
}

// PromptIndustry 行业分类，管理员自建，与同步分组互不干扰。
type PromptIndustry struct {
	ID   string `json:"id" gorm:"primaryKey;size:64"`
	Name string `json:"name" gorm:"size:64"`
	Sort int    `json:"sort"`
}

// PromptIndustryLink 提示词与行业分类的多对多关联。
type PromptIndustryLink struct {
	PromptID   string `json:"promptId" gorm:"primaryKey;size:191"`
	IndustryID string `json:"industryId" gorm:"primaryKey;size:64"`
}

// PromptList 提示词分页结果。
type PromptList struct {
	Items      []Prompt `json:"items"`
	Tags       []string `json:"tags"`
	Categories []string `json:"categories"`
	Total      int      `json:"total"`
}

// PromptCategory 提示词分类。
type PromptCategory struct {
	Category    string            `json:"category" gorm:"primaryKey"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	GithubURL   string            `json:"githubUrl"`
	SourceURL   string            `json:"sourceUrl,omitempty"`
	FieldMap    map[string]string `json:"fieldMap,omitempty"`
	Remote      bool              `json:"remote"`
	BuiltIn     bool              `json:"builtIn"`
	Enabled     bool              `json:"enabled"`
	UpdatedAt   string            `json:"updatedAt"`
}

// PromptSourcesConfig settings 表中 prompt-sources 的存储结构。
type PromptSourcesConfig struct {
	DisabledBuiltIn []string         `json:"disabledBuiltIn"`
	CustomSources   []PromptCategory `json:"customSources"`
}
