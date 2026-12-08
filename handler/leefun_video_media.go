package handler

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"mime"
	"strings"
	"time"

	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/service"
)

// LeeFun 的视频接口只接受可公网访问的 URL，既不支持 multipart 文件上传，也不接受
// data URL。前端在部分路径上仍会把参考图编码成 data URL，因此这里在转发前做一次
// 兜底：把 data: 开头的值上传到对象存储，替换成公网 URL。
//
// 没有配置对象存储时保持原样返回，让上游给出明确错误，而不是静默把请求改坏。
const leefunVideoProtocol = "leefun-video"

const maxInlineMediaBytes = 25 << 20 // 25MB，超过则拒绝，避免把请求体撑爆

// isLeeFunChannel 指图片/文本渠道；视频有独立的 leefun-video protocol。
func isLeeFunChannel(channel model.ModelChannel) bool {
	return strings.EqualFold(strings.TrimSpace(channel.Protocol), "leefun")
}

func isLeeFunVideoChannel(channel model.ModelChannel) bool {
	return strings.EqualFold(strings.TrimSpace(channel.Protocol), leefunVideoProtocol)
}

// normalizeLeeFunInlineMedia 遍历请求体，把内联的 data URL 换成已上传的 URL。
func normalizeLeeFunInlineMedia(ctx context.Context, body []byte, contentType string) ([]byte, error) {
	if !strings.Contains(contentType, "json") && !json.Valid(body) {
		return body, nil
	}

	var payload any
	if err := json.Unmarshal(body, &payload); err != nil {
		// 非 JSON（例如 multipart）原样放行，交给上游报错。
		return body, nil
	}

	changed, err := rewriteInlineMedia(ctx, payload)
	if err != nil {
		return nil, err
	}
	if !changed {
		return body, nil
	}

	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return encoded, nil
}

// rewriteInlineMedia 递归替换所有 data: 字符串，返回是否有改动。
func rewriteInlineMedia(ctx context.Context, node any) (bool, error) {
	switch value := node.(type) {
	case map[string]any:
		changed := false
		for key, child := range value {
			if text, ok := child.(string); ok && strings.HasPrefix(text, "data:") {
				url, err := uploadInlineMedia(ctx, text)
				if err != nil {
					return false, err
				}
				value[key] = url
				changed = true
				continue
			}
			childChanged, err := rewriteInlineMedia(ctx, child)
			if err != nil {
				return false, err
			}
			changed = changed || childChanged
		}
		return changed, nil

	case []any:
		changed := false
		for index, child := range value {
			if text, ok := child.(string); ok && strings.HasPrefix(text, "data:") {
				url, err := uploadInlineMedia(ctx, text)
				if err != nil {
					return false, err
				}
				value[index] = url
				changed = true
				continue
			}
			childChanged, err := rewriteInlineMedia(ctx, child)
			if err != nil {
				return false, err
			}
			changed = changed || childChanged
		}
		return changed, nil

	default:
		return false, nil
	}
}

// uploadInlineMedia 把 "data:image/png;base64,..." 这样的一段内容落到对象存储。
func uploadInlineMedia(ctx context.Context, dataURL string) (string, error) {
	// data:[<mime>][;base64],<payload>
	comma := strings.IndexByte(dataURL, ',')
	if comma < 0 {
		return "", fmt.Errorf("视频参考图的 data URL 格式无效")
	}

	header := dataURL[len("data:"):comma]
	payload := dataURL[comma+1:]

	mediaType := "application/octet-stream"
	isBase64 := false
	for _, part := range strings.Split(header, ";") {
		trimmed := strings.TrimSpace(part)
		if strings.EqualFold(trimmed, "base64") {
			isBase64 = true
			continue
		}
		if trimmed != "" {
			mediaType = trimmed
		}
	}

	if len(payload) > maxInlineMediaBytes {
		return "", fmt.Errorf("视频参考图过大（超过 25MB），请先上传后再引用 URL")
	}

	var raw []byte
	if isBase64 {
		decoded, err := base64.StdEncoding.DecodeString(payload)
		if err != nil {
			return "", fmt.Errorf("视频参考图解码失败: %w", err)
		}
		raw = decoded
	} else {
		raw = []byte(payload)
	}

	extension := ""
	if extensions, err := mime.ExtensionsByType(mediaType); err == nil && len(extensions) > 0 {
		extension = extensions[0]
	}

	filename := fmt.Sprintf("video-ref-%d%s", time.Now().UnixNano(), extension)
	return uploadVideoMediaBytes(ctx, filename, mediaType, raw)
}

// uploadVideoMediaBytes 把一段二进制落到对象存储并返回可访问地址。
// multipart 表单与 data URL 两条路径共用，避免重复实现上传细节。
func uploadVideoMediaBytes(ctx context.Context, filename string, mediaType string, data []byte) (string, error) {
	if len(data) == 0 {
		return "", fmt.Errorf("视频参考文件为空")
	}
	if mediaType == "" {
		mediaType = "application/octet-stream"
	}

	uploaded, err := service.UploadStorageObjectWithProvider(ctx, filename, mediaType, data, nil)
	if err != nil {
		return "", fmt.Errorf("视频参考文件上传失败: %w", err)
	}
	if strings.TrimSpace(uploaded.URL) == "" {
		return "", fmt.Errorf("视频参考文件上传成功但没有返回可访问地址")
	}
	return uploaded.URL, nil
}