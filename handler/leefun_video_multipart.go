package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"strconv"
	"strings"
)

// 画布的默认视频分支发出的是 multipart/form-data（OpenAI 官方也是这样），而
// LeeFun 的 /v1/videos 只解析 JSON，参考图必须是可公网访问的 URL。这里在转发前
// 把表单拆开：文件先上传到对象存储换成 URL，字段名映射到 VideoRequest。
var leefunMultipartFileFields = map[string]string{
	"input_reference[]": "images",
	"input_reference":   "images",
	"images":            "images",
	"images[]":          "images",
	"video_reference[]": "videos",
	"video_reference":   "videos",
	"videos":            "videos",
	"videos[]":          "videos",
	"audio_reference[]": "audios",
	"audio_reference":   "audios",
	"audios":            "audios",
	"audios[]":          "audios",
	"first_frame_url":   "first_frame",
	"first_frame":       "first_frame",
	"last_frame_url":    "last_frame",
	"last_frame":        "last_frame",
}

// 这些表单字段在 VideoRequest 里是 URL 数组，其余文本字段原样透传。
func convertLeeFunMultipartVideo(ctx context.Context, body []byte, contentType string) ([]byte, string, error) {
	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil || !strings.HasPrefix(mediaType, "multipart/") {
		return body, contentType, nil
	}
	boundary := params["boundary"]
	if boundary == "" {
		return body, contentType, nil
	}

	reader := multipart.NewReader(bytes.NewReader(body), boundary)
	payload := map[string]any{}
	collections := map[string][]string{}

	for {
		part, partErr := reader.NextPart()
		if partErr == io.EOF {
			break
		}
		if partErr != nil {
			return nil, "", fmt.Errorf("解析视频表单失败: %w", partErr)
		}

		field := part.FormName()
		filename := part.FileName()

		if filename == "" {
			value, _ := io.ReadAll(io.LimitReader(part, 1<<20))
			text := strings.TrimSpace(string(value))
			if text == "" {
				continue
			}
			if target, ok := leefunMultipartFileFields[field]; ok {
				// 文本形式的 URL 直接落到目标字段
				if target == "first_frame" || target == "last_frame" {
					payload[target] = text
				} else {
					collections[target] = append(collections[target], text)
				}
				continue
			}
			payload[field] = text
			continue
		}

		data, readErr := io.ReadAll(io.LimitReader(part, maxInlineMediaBytes))
		if readErr != nil {
			return nil, "", fmt.Errorf("读取视频参考文件失败: %w", readErr)
		}

		partType := part.Header.Get("Content-Type")
		if partType == "" {
			partType = "application/octet-stream"
		}
		name := fmt.Sprintf("video-ref-%s", filename)
		url, uploadErr := uploadVideoMediaBytes(ctx, name, partType, data)
		if uploadErr != nil {
			return nil, "", uploadErr
		}

		target, ok := leefunMultipartFileFields[field]
		if !ok {
			// 未知文件字段一律当参考图，避免静默丢素材
			target = "images"
		}
		if target == "first_frame" || target == "last_frame" {
			payload[target] = url
			continue
		}
		collections[target] = append(collections[target], url)
	}

	for key, values := range collections {
		if len(values) > 0 {
			payload[key] = values
		}
	}

	// 数值字段在表单里都是字符串，转回数字，否则上游按 JSON 解析会报类型错误。
	for _, key := range []string{"seconds", "duration", "seed"} {
		if text, ok := payload[key].(string); ok {
			if number, convErr := strconv.Atoi(text); convErr == nil {
				payload[key] = number
			}
		}
	}
	for _, key := range []string{"generate_audio", "archive", "unlimited_quota"} {
		if text, ok := payload[key].(string); ok {
			payload[key] = strings.EqualFold(text, "true")
		}
	}

	if model, ok := payload["model"].(string); !ok || strings.TrimSpace(model) == "" {
		return nil, "", fmt.Errorf("视频请求缺少 model 字段")
	}

	encoded, marshalErr := json.Marshal(payload)
	if marshalErr != nil {
		return nil, "", fmt.Errorf("组装视频请求失败: %w", marshalErr)
	}
	return encoded, "application/json", nil
}