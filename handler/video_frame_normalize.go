package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/textproto"
	"strings"
)

// canvasFrameFields 是画布约定的首尾帧表单字段，只有 LeeFun 协议认识。
var canvasFrameFields = []string{"first_frame_url", "last_frame_url"}

// normalizeCanvasFrameFields 把画布自己的首尾帧字段改成上游能接受的写法。
//
// LeeFun 渠道自己会映射到 first_frame / last_frame，其余渠道多为 OpenAI 兼容
// 实现，只认识 input_reference，直接透传 first_frame_url 会得到
// 「unexpected file field」。
//
// 首帧转成 input_reference（多张参考图一并保留），尾帧没有等价字段，
// 丢弃并在日志里说明，避免请求整体失败。
func normalizeCanvasFrameFields(body []byte, contentType string) ([]byte, string, error) {
	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		return body, contentType, nil
	}

	if strings.HasPrefix(mediaType, "multipart/") {
		return normalizeFrameFormData(body, params["boundary"], contentType)
	}
	if strings.Contains(mediaType, "json") {
		return normalizeFrameJSON(body, contentType)
	}
	return body, contentType, nil
}

// normalizeFrameFormData 重写 multipart 表单里的首尾帧字段。
func normalizeFrameFormData(body []byte, boundary string, originalContentType string) ([]byte, string, error) {
	if boundary == "" {
		return body, originalContentType, nil
	}

	reader := multipart.NewReader(bytes.NewReader(body), boundary)
	buffer := &bytes.Buffer{}
	writer := multipart.NewWriter(buffer)
	hasFrame := false
	hasReference := false

	for {
		part, partErr := reader.NextPart()
		if partErr == io.EOF {
			break
		}
		if partErr != nil {
			return nil, "", fmt.Errorf("解析视频表单失败: %w", partErr)
		}

		field := part.FormName()
		isFrame := field == "first_frame_url" || field == "last_frame_url"
		if field == "input_reference" || field == "input_reference[]" {
			hasReference = true
		}

		if !isFrame {
			if copyErr := copyFormPart(writer, part, field); copyErr != nil {
				return nil, "", copyErr
			}
			continue
		}

		data, readErr := io.ReadAll(io.LimitReader(part, maxInlineMediaBytes))
		if readErr != nil {
			return nil, "", fmt.Errorf("读取首尾帧失败: %w", readErr)
		}
		if field == "last_frame_url" {
			// 上游没有尾帧字段，丢掉但保持请求可继续。
			continue
		}
		if hasReference {
			// 已经有参考图就不覆盖，避免上游只支持单张时丢掉用户的选择。
			continue
		}
		hasFrame = true
		if writeErr := writeFormPart(writer, "input_reference", part.Header.Get("Content-Type"), data); writeErr != nil {
			return nil, "", writeErr
		}
	}

	if !hasFrame {
		// 没动过请求体时必须把原始 Content-Type 带回去，
		// 否则调用方会把 multipart 当成 JSON 发出去，上游读不到 model。
		return body, originalContentType, nil
	}
	if closeErr := writer.Close(); closeErr != nil {
		return nil, "", closeErr
	}
	return buffer.Bytes(), writer.FormDataContentType(), nil
}

// normalizeFrameJSON 处理 JSON 请求体里的首尾帧字段。
func normalizeFrameJSON(body []byte, originalContentType string) ([]byte, string, error) {
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return body, originalContentType, nil
	}

	changed := false
	for _, field := range canvasFrameFields {
		value, ok := payload[field]
		if !ok {
			continue
		}
		delete(payload, field)
		changed = true
		if field != "first_frame_url" {
			continue
		}
		// 只把首帧当成参考图，已有 input_reference 时保留原值。
		if _, exists := payload["input_reference"]; !exists {
			if text, isText := value.(string); isText && text != "" {
				payload["input_reference"] = text
			}
		}
	}
	if !changed {
		return body, originalContentType, nil
	}

	encoded, encodeErr := json.Marshal(payload)
	if encodeErr != nil {
		return nil, "", encodeErr
	}
	return encoded, "application/json", nil
}

// copyFormPart 原样复制一个表单分段。
func copyFormPart(writer *multipart.Writer, part *multipart.Part, field string) error {
	data, err := io.ReadAll(io.LimitReader(part, maxInlineMediaBytes))
	if err != nil {
		return err
	}
	return writeFormPart(writer, field, part.Header.Get("Content-Type"), data, part.FileName())
}

// writeFormPart 写一个表单分段，带文件名时保持文件语义。
func writeFormPart(writer *multipart.Writer, field string, contentType string, data []byte, filenames ...string) error {
	name := ""
	if len(filenames) > 0 {
		name = filenames[0]
	}

	if name == "" {
		part, err := writer.CreateFormField(field)
		if err != nil {
			return err
		}
		_, err = part.Write(data)
		return err
	}

	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, field, name))
	if contentType != "" {
		header.Set("Content-Type", contentType)
	}
	part, err := writer.CreatePart(header)
	if err != nil {
		return err
	}
	_, err = part.Write(data)
	return err
}
