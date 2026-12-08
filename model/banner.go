package model

// Banner 首页轮播图，由管理后台维护。
type Banner struct {
	ID        string `json:"id" gorm:"primaryKey"`
	ImageURL  string `json:"imageUrl"`
	Title     string `json:"title" gorm:"size:191"`
	Subtitle  string `json:"subtitle" gorm:"size:255"`
	Link      string `json:"link" gorm:"size:1024"`
	Sort      int    `json:"sort" gorm:"index"`
	Enabled   bool   `json:"enabled" gorm:"index"`
	CreatedAt string `json:"createdAt" gorm:"size:64"`
	UpdatedAt string `json:"updatedAt" gorm:"size:64"`
}
