package repository

import (
	"errors"

	"github.com/tigerowo/infinite-canvas/model"
	"gorm.io/gorm"
)

// GetUserUpstreamToken 读取用户保存的上游凭据，未命中返回 ok=false。
func GetUserUpstreamToken(userID string) (model.UserUpstreamToken, bool, error) {
	db, err := DB()
	if err != nil {
		return model.UserUpstreamToken{}, false, err
	}
	credential := model.UserUpstreamToken{}
	err = db.Where("user_id = ?", userID).First(&credential).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.UserUpstreamToken{}, false, nil
	}
	return credential, err == nil, err
}

// SaveUserUpstreamToken 按用户 ID 覆盖保存上游凭据。
func SaveUserUpstreamToken(credential model.UserUpstreamToken) (model.UserUpstreamToken, error) {
	db, err := DB()
	if err != nil {
		return credential, err
	}
	return credential, db.Save(&credential).Error
}

// DeleteUserUpstreamToken 删除用户保存的上游凭据。
func DeleteUserUpstreamToken(userID string) error {
	db, err := DB()
	if err != nil {
		return err
	}
	return db.Delete(&model.UserUpstreamToken{}, "user_id = ?", userID).Error
}
