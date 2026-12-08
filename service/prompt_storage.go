package service

import (
	"context"
	"errors"
	"io"
	"log"
	"strings"

	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/repository"
)

// currentPrivateStorage 读取当前生效的私有存储配置。
func currentPrivateStorage() (model.PrivateStorageSetting, error) {
	settings, err := repository.GetSettings()
	if err != nil {
		return model.PrivateStorageSetting{}, err
	}
	return normalizePrivateStorageSetting(settings.Private.Storage), nil
}

// logStorageCleanup 记录对象清理失败，不向上抛错。
func logStorageCleanup(kind string, id string, err error) {
	log.Printf("storage cleanup failed kind=%s id=%s err=%v", kind, id, err)
}

const maxAdoptCoverBytes = 10 << 20

// deletePromptCoverObject 删除提示词封面在对象存储里的副本。
//
// 只处理指向自己存储的地址，外部图床跳过；失败只记录日志，不阻塞删除，
// 因为对象泄漏比删不掉容易补救。
func deletePromptCoverObject(item model.Prompt) {
	key, provider, ok := resolveOwnStorageObject(item.CoverURL)
	if !ok {
		return
	}
	if err := deleteStorageObjectData(provider, key); err != nil {
		logStorageCleanup("prompt cover", item.ID, err)
	}
}

// resolveOwnStorageObject 把自家对象存储的 URL 反解成对象键与提供方。
func resolveOwnStorageObject(url string) (string, model.StorageProvider, bool) {
	if strings.TrimSpace(url) == "" {
		return "", model.StorageProvider{}, false
	}
	storage, err := currentPrivateStorage()
	if err != nil {
		return "", model.StorageProvider{}, false
	}
	provider, err := selectStorageProvider(storage)
	if err != nil {
		return "", model.StorageProvider{}, false
	}
	base := strings.TrimRight(strings.TrimSpace(provider.PublicBaseURL), "/")
	if base == "" || !strings.HasPrefix(url, base+"/") {
		return "", model.StorageProvider{}, false
	}
	key := strings.TrimPrefix(url, base+"/")
	return key, provider, key != ""
}

// AdoptPrompt 把同步项复制成一份手动内容，原记录保持不动。
//
// 副本会带走原封面（转存到对象存储）、标题、提示词、标签与行业分类，
// 之后与同步流程互不干扰。
func AdoptPrompt(id string) (model.Prompt, error) {
	original, ok, err := repository.GetPrompt(id)
	if err != nil {
		return model.Prompt{}, err
	}
	if !ok {
		return model.Prompt{}, errors.New("提示词不存在")
	}

	cover := original.CoverURL
	if cover != "" {
		if _, provider, own := resolveOwnStorageObject(cover); !own && provider.Type != "" {
			// 有可用对象存储才转存封面；没配存储时保留原地址，
			// 否则转存必然失败，整个复制动作也跟着做不了。
			mirrored, mirrorErr := adoptRemoteCover(cover)
			if mirrorErr != nil {
				return model.Prompt{}, mirrorErr
			}
			cover = mirrored
		}
	}

	copied := original
	copied.ID = ""
	copied.Source = model.PromptSourceManual
	copied.AdoptedFrom = original.ID
	copied.CoverURL = cover
	copied.CreatedAt = ""
	copied.UpdatedAt = ""
	copied.Industries = nil

	saved, err := SavePrompt(copied)
	if err != nil {
		return model.Prompt{}, err
	}
	// 行业关联一并复制，副本可直接沿用原分类。
	if ids := repository.PromptIndustryIDs(original.ID); len(ids) > 0 {
		_ = repository.ReplacePromptIndustries(saved.ID, ids)
		saved.Industries = ids
	}
	return saved, nil
}

// adoptRemoteCover 下载远程封面并转存到对象存储，返回新地址。
func adoptRemoteCover(url string) (string, error) {
	response, err := SafeProxyHTTPClient().Get(url)
	if err != nil {
		return "", errors.New("下载封面失败：" + err.Error())
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", errors.New("下载封面失败：" + response.Status)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxAdoptCoverBytes))
	if err != nil {
		return "", errors.New("读取封面失败：" + err.Error())
	}
	if len(data) == 0 {
		return "", errors.New("封面内容为空")
	}
	contentType := response.Header.Get("Content-Type")
	if strings.TrimSpace(contentType) == "" {
		contentType = "image/webp"
	}
	uploaded, err := UploadStorageObject(context.Background(), "prompt-cover", contentType, data)
	if err != nil {
		return "", err
	}
	return uploaded.URL, nil
}
