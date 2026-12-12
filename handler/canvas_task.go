package handler

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"path/filepath"
	"strings"
	"time"

	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/service"
)

func StopCanvasTask(w http.ResponseWriter, r *http.Request) {
	user, ok := service.UserFromContext(r.Context())
	if !ok {
		Fail(w, "未登录或权限不足")
		return
	}
	var input struct {
		Kind     string `json:"kind"`
		ID       string `json:"id"`
		Workflow bool   `json:"workflow"`
		Source   string `json:"source"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		Fail(w, "请求参数无效")
		return
	}
	stopped, err := service.StopCanvasTask(user.ID, input.Kind, input.ID, input.Workflow, input.Source)
	if err != nil {
		FailError(w, err)
		return
	}
	OK(w, map[string]bool{"stopped": stopped})
}

func CreateCanvasImageTask(w http.ResponseWriter, r *http.Request) {
	user, ok := service.UserFromContext(r.Context())
	if !ok {
		Fail(w, "未登录或权限不足")
		return
	}
	body, contentType, endpoint, source, nodeID, sourceID, clientTaskID, prompt, channelID, err := readCanvasTaskAIRequest(r, "/images/generations")
	if err != nil {
		Fail(w, err.Error())
		return
	}
	modelName := readAIModelFromBody(body, contentType)
	if strings.TrimSpace(modelName) == "" {
		Fail(w, "缺少模型名称")
		return
	}
	channelID = firstNonEmpty(channelID, r.Header.Get("X-Model-Channel-ID"))
	userChannelID := r.Header.Get(userModelChannelHeader)
	if strings.TrimSpace(channelID) == "" && strings.TrimSpace(userChannelID) == "" {
		Fail(w, "缺少模型渠道")
		return
	}
	channel, resolvedUserChannelID, err := selectAIRequestChannel(user, modelName, channelID, userChannelID, true)
	if err != nil {
		log.Printf("canvas image task select channel failed: model=%s err=%v", modelName, err)
		failAIChannelSelect(w, err, "AI 接口请求失败")
		return
	}
	task, err := service.CreateCanvasImageTask(service.CanvasImageTaskCreateInput{
		UserID:          user.ID,
		UserDisplayName: firstNonEmpty(user.DisplayName, user.Username),
		Source:          source,
		SourceID:        sourceID,
		NodeID:          nodeID,
		ClientTaskID:    clientTaskID,
		Model:           modelName,
		ChannelID:       channel.ID,
		UserChannelID:   resolvedUserChannelID,
		ChannelName:     channel.Name,
		Prompt:          prompt,
		GenerationType:  strings.TrimPrefix(endpoint, "/images/"),
		Endpoint:        endpoint,
		ContentType:     contentType,
		RequestBody:     summarizeAIRequest(body, contentType),
	})
	if err != nil {
		log.Printf("create canvas image task failed: user=%s err=%v", user.ID, err)
		Fail(w, "AI 接口请求失败")
		return
	}
	OK(w, service.CanvasImageTaskResponse(task))
	go runCanvasImageTask(task, user, body, contentType, task.ChannelID, task.UserChannelID)
}

func GetCanvasImageTask(w http.ResponseWriter, r *http.Request, id string) {
	user, ok := service.UserFromContext(r.Context())
	if !ok {
		Fail(w, "未登录或权限不足")
		return
	}
	task, found, err := service.GetUserCanvasImageTask(user.ID, id)
	if err != nil {
		log.Printf("read canvas image task failed: user=%s id=%s err=%v", user.ID, id, err)
		Fail(w, "AI 接口请求失败")
		return
	}
	if !found {
		Fail(w, "图片任务不存在")
		return
	}
	OK(w, service.CanvasImageTaskResponse(task))
}

func UserCanvasImageTasks(w http.ResponseWriter, r *http.Request) {
	user, ok := service.UserFromContext(r.Context())
	if !ok {
		Fail(w, "未登录或权限不足")
		return
	}
	tasks, err := service.ListUserCanvasImageTasks(user.ID, readCanvasTaskSources(r), 100)
	if err != nil {
		log.Printf("list canvas image tasks failed: user=%s err=%v", user.ID, err)
		Fail(w, "AI 接口请求失败")
		return
	}
	OK(w, tasks)
}

func BatchCanvasImageTasks(w http.ResponseWriter, r *http.Request) {
	user, ok := service.UserFromContext(r.Context())
	if !ok {
		Fail(w, "未登录或权限不足")
		return
	}
	var request struct {
		IDs []string `json:"ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		Fail(w, "图片任务参数无效")
		return
	}
	tasks, err := service.BatchUserCanvasImageTasks(user.ID, request.IDs)
	if err != nil {
		log.Printf("batch canvas image tasks failed: user=%s err=%v", user.ID, err)
		Fail(w, "AI 接口请求失败")
		return
	}
	OK(w, tasks)
}

func DeleteUserCanvasImageTask(w http.ResponseWriter, r *http.Request, id string) {
	user, ok := service.UserFromContext(r.Context())
	if !ok {
		Fail(w, "未登录或权限不足")
		return
	}
	if strings.TrimSpace(id) == "" {
		Fail(w, "图片任务不存在")
		return
	}
	if err := service.DeleteUserCanvasImageTask(user.ID, id); err != nil {
		log.Printf("delete canvas image task failed: user=%s id=%s err=%v", user.ID, id, err)
		Fail(w, "AI 接口请求失败")
		return
	}
	OK(w, map[string]any{"deleted": true})
}

func CreateCanvasAudioTask(w http.ResponseWriter, r *http.Request) {
	user, ok := service.UserFromContext(r.Context())
	if !ok {
		Fail(w, "未登录或权限不足")
		return
	}
	body, contentType, endpoint, _, nodeID, sourceID, clientTaskID, prompt, channelID, err := readCanvasTaskAIRequest(r, "/audio/speech")
	if err != nil {
		Fail(w, err.Error())
		return
	}
	modelName := readAIModelFromBody(body, contentType)
	if strings.TrimSpace(modelName) == "" {
		Fail(w, "缺少模型名称")
		return
	}
	channelID = firstNonEmpty(channelID, r.Header.Get("X-Model-Channel-ID"))
	userChannelID := r.Header.Get(userModelChannelHeader)
	if strings.TrimSpace(channelID) == "" && strings.TrimSpace(userChannelID) == "" {
		Fail(w, "缺少模型渠道")
		return
	}
	channel, resolvedUserChannelID, err := selectAIRequestChannel(user, modelName, channelID, userChannelID, true)
	if err != nil {
		log.Printf("canvas audio task select channel failed: model=%s err=%v", modelName, err)
		failAIChannelSelect(w, err, "AI 接口请求失败")
		return
	}
	task, err := service.CreateCanvasAudioTask(service.CanvasAudioTaskCreateInput{
		UserID:          user.ID,
		UserDisplayName: firstNonEmpty(user.DisplayName, user.Username),
		SourceID:        sourceID,
		NodeID:          nodeID,
		ClientTaskID:    clientTaskID,
		Model:           modelName,
		ChannelID:       channel.ID,
		UserChannelID:   resolvedUserChannelID,
		ChannelName:     channel.Name,
		Prompt:          prompt,
		Endpoint:        endpoint,
		ContentType:     contentType,
		RequestBody:     summarizeAIRequest(body, contentType),
	})
	if err != nil {
		log.Printf("create canvas audio task failed: user=%s err=%v", user.ID, err)
		Fail(w, "AI 接口请求失败")
		return
	}
	OK(w, service.CanvasAudioTaskResponse(task))
	go runCanvasAudioTask(task, user, body, contentType, task.ChannelID, task.UserChannelID)
}

func GetCanvasAudioTask(w http.ResponseWriter, r *http.Request, id string) {
	user, ok := service.UserFromContext(r.Context())
	if !ok {
		Fail(w, "未登录或权限不足")
		return
	}
	task, found, err := service.GetUserCanvasAudioTask(user.ID, id)
	if err != nil {
		log.Printf("read canvas audio task failed: user=%s id=%s err=%v", user.ID, id, err)
		Fail(w, "AI 接口请求失败")
		return
	}
	if !found {
		Fail(w, "音频任务不存在")
		return
	}
	OK(w, service.CanvasAudioTaskResponse(task))
}

func runCanvasImageTask(task model.CanvasImageTask, user model.AuthUser, body []byte, contentType string, channelID string, userChannelID string) {
	ctx, cleanup, err := service.CanvasTaskContext("image", task.UserID, task.ID)
	if err != nil {
		return
	}
	defer cleanup()
	// 注入用户身份：后续把内联图/上游图转存对象存储时要检查 canUseGlobalStorage，
	// 脱离请求的 ctx 会让它判定为「服务端对象存储未启用」，即使 OSS 已经配好。
	ctx = service.WithUser(ctx, user)
	current := taskTime()
	task.Status = "processing"
	task.Progress = 10
	task.StartedAt = current
	task, _ = service.SaveCanvasImageTask(task)

	payload, status, responseContentType, err := executeCanvasAIRequest(ctx, user, task.Endpoint, body, contentType, channelID, userChannelID, func(progress int) {
		if progress > task.Progress {
			task.Progress = min(progress, 99)
			task, _ = service.SaveCanvasImageTask(task)
		}
	})
	if ctx.Err() != nil {
		return
	}
	if err != nil {
		saveFailedCanvasImageTask(task, err.Error(), err.Error())
		return
	}
	responseDetail := fmt.Sprintf("响应大小：%d bytes；Content-Type：%s", len(payload), responseContentType)
	if status >= http.StatusBadRequest {
		message := readUpstreamAIErrorMessage(payload, status)
		saveFailedCanvasImageTask(task, message, responseDetail)
		return
	}
	if message := readWrappedTaskError(payload); message != "" {
		saveFailedCanvasImageTask(task, message, responseDetail)
		return
	}
	translationInput, _ := service.ReadParameterTranslationInput(body)
	collectAll := translationInput != nil || allAIProtocolImageResults(task.Model)
	imageURLs, mimeType, bytes, err := imageURLsFromAIResponse(payload, responseContentType, collectAll, task.Endpoint == "/chat/completions")
	if err != nil {
		saveFailedCanvasImageTask(task, err.Error(), responseDetail)
		return
	}
	// 上游有时直接返回 data:image/...;base64 的内联图片。
	// 直接存进 image_url 会让单条记录膨胀到几 MB，前端拉状态、
	// 写 IndexedDB 都会失败，界面就一直卡在「生成中」。
	// 这里先把内联图片落到对象存储，换成可访问的 URL。
	imageURLs, persistErr := persistCanvasImages(ctx, imageURLs)
	if persistErr != nil {
		// 图片原文不入库是硬约束：转存不了就明确失败，
		// 不要把几 MB 的 base64 写进 image_url。
		saveFailedCanvasImageTask(task, "图片已生成但无法保存："+persistErr.Error(), responseDetail)
		return
	}

	task.Status = "completed"
	task.Progress = 100
	task.CompletedAt = taskTime()
	task.ImageURL = imageURLs[0]
	if len(imageURLs) > 1 {
		task.ImageURLs = imageURLs
	}
	task.StorageKey = ""
	task.MimeType = mimeType
	task.Bytes = bytes
	task.Width = 0
	task.Height = 0
	task.Error = ""
	task.ErrorDetail = ""
	_, _ = service.SaveCanvasImageTask(task)
}

func runCanvasAudioTask(task model.CanvasAudioTask, user model.AuthUser, body []byte, contentType string, channelID string, userChannelID string) {
	ctx, cleanup, err := service.CanvasTaskContext("audio", task.UserID, task.ID)
	if err != nil {
		return
	}
	defer cleanup()
	current := taskTime()
	task.Status = "processing"
	task.Progress = 10
	task.StartedAt = current
	task, _ = service.SaveCanvasAudioTask(task)

	payload, status, responseContentType, err := executeCanvasAIRequest(ctx, user, task.Endpoint, body, contentType, channelID, userChannelID, func(progress int) {
		if progress > task.Progress {
			task.Progress = min(progress, 99)
			task, _ = service.SaveCanvasAudioTask(task)
		}
	})
	if ctx.Err() != nil {
		return
	}
	if err != nil {
		saveFailedCanvasAudioTask(task, err.Error(), err.Error())
		return
	}
	if status >= http.StatusBadRequest {
		message := readUpstreamAIErrorMessage(payload, status)
		saveFailedCanvasAudioTask(task, message, string(payload))
		return
	}
	if message := readWrappedTaskError(payload); message != "" {
		saveFailedCanvasAudioTask(task, message, string(payload))
		return
	}
	mimeType := strings.TrimSpace(strings.Split(responseContentType, ";")[0])
	if mimeType == "" {
		mimeType = strings.TrimSpace(http.DetectContentType(payload))
	}
	if strings.Contains(mimeType, "json") {
		var result struct {
			Provider string `json:"provider"`
			AudioURL string `json:"audio_url"`
			MimeType string `json:"mime_type"`
		}
		if json.Unmarshal(payload, &result) == nil && result.AudioURL != "" && (result.Provider == "parameter-translation" || result.Provider == service.ModelChannelProtocolUCloud || (service.AutoDLModelKind(task.Model) == "audio" && result.Provider == service.ModelChannelProtocolAutoDL)) {
			task.Status, task.Progress, task.CompletedAt = "completed", 100, taskTime()
			task.AudioURL, task.MimeType, task.ResponseBody = result.AudioURL, result.MimeType, string(payload)
			task.Error, task.ErrorDetail = "", ""
			_, _ = service.SaveCanvasAudioTask(task)
			return
		}
		saveFailedCanvasAudioTask(task, "音频接口没有返回音频文件", string(payload))
		return
	}
	if task.ContentType != "" && strings.HasPrefix(task.ContentType, "audio/") {
		mimeType = task.ContentType
	}
	task.Status = "completed"
	task.Progress = 100
	task.CompletedAt = taskTime()
	task.ResponseBody = "[binary audio]"
	// 音频同样只存链接：先把字节落到对象存储，拿不到地址就明确失败。
	audioURL, persistErr := uploadVideoMediaBytes(ctx, fmt.Sprintf("canvas-audio-%d", time.Now().UnixNano()), mimeType, payload)
	if persistErr != nil {
		saveFailedCanvasAudioTask(task, "音频已生成但无法保存："+persistErr.Error(), fmt.Sprintf("响应大小：%d bytes", len(payload)))
		return
	}
	task.AudioURL = audioURL
	task.StorageKey = ""
	task.MimeType = mimeType
	task.Bytes = int64(len(payload))
	task.Error = ""
	task.ErrorDetail = ""
	_, _ = service.SaveCanvasAudioTask(task)
}

func executeCanvasAIRequest(ctx context.Context, user model.AuthUser, endpoint string, body []byte, contentType string, channelID string, userChannelID string, onProgress ...func(int)) ([]byte, int, string, error) {
	request := httptest.NewRequest(http.MethodPost, "http://canvas.local/api/v1"+endpoint, bytes.NewReader(body))
	request = request.WithContext(service.WithUser(ctx, user))
	request.Header.Set("X-Canvas-Node-Request", "true")
	if len(onProgress) > 0 {
		request = request.WithContext(context.WithValue(request.Context(), parameterTranslationProgressKey{}, onProgress[0]))
	}
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	if strings.TrimSpace(userChannelID) != "" {
		request.Header.Set(userModelChannelHeader, userChannelID)
	} else if strings.TrimSpace(channelID) != "" {
		request.Header.Set("X-Model-Channel-ID", channelID)
	}
	recorder := httptest.NewRecorder()
	proxyAIRequest(recorder, request, endpoint)
	response := recorder.Result()
	defer response.Body.Close()
	return recorder.Body.Bytes(), response.StatusCode, response.Header.Get("Content-Type"), nil
}

func saveFailedCanvasImageTask(task model.CanvasImageTask, message string, detail string) {
	task.Status = "failed"
	task.CompletedAt = taskTime()
	task.Error = firstNonEmpty(message, "图片生成失败")
	task.ErrorDetail = detail
	_, _ = service.SaveCanvasImageTask(task)
}

func saveFailedCanvasAudioTask(task model.CanvasAudioTask, message string, detail string) {
	task.Status = "failed"
	task.CompletedAt = taskTime()
	task.Error = firstNonEmpty(message, "音频生成失败")
	task.ErrorDetail = detail
	_, _ = service.SaveCanvasAudioTask(task)
}

func readCanvasTaskAIRequest(r *http.Request, fallbackEndpoint string) ([]byte, string, string, string, string, string, string, string, string, error) {
	contentType := r.Header.Get("Content-Type")
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, "", "", "", "", "", "", "", "", err
	}
	if strings.HasPrefix(contentType, "multipart/form-data") {
		body, cleanedContentType, meta, err := stripCanvasTaskMultipartFields(raw, contentType, strings.HasPrefix(fallbackEndpoint, "/images/"))
		if err != nil {
			return nil, "", "", "", "", "", "", "", "", err
		}
		endpoint := firstNonEmpty(meta["_canvas_endpoint"], fallbackEndpoint)
		return body, cleanedContentType, endpoint, meta["_canvas_source"], meta["_canvas_node_id"], meta["_canvas_source_id"], meta["_canvas_task_id"], meta["_canvas_prompt"], meta["_canvas_channel_id"], nil
	}
	var wrapper struct {
		Endpoint     string          `json:"endpoint"`
		Source       string          `json:"source"`
		NodeID       string          `json:"nodeId"`
		SourceID     string          `json:"sourceId"`
		ClientTaskID string          `json:"clientTaskId"`
		TaskID       string          `json:"taskId"`
		Prompt       string          `json:"prompt"`
		ChannelID    string          `json:"channelId"`
		RequestBody  json.RawMessage `json:"requestBody"`
		Request      json.RawMessage `json:"request"`
	}
	if err := json.Unmarshal(raw, &wrapper); err != nil {
		return nil, "", "", "", "", "", "", "", "", err
	}
	body := wrapper.RequestBody
	if len(body) == 0 {
		body = wrapper.Request
	}
	if len(body) == 0 {
		return nil, "", "", "", "", "", "", "", "", errors.New("任务请求体不能为空")
	}
	endpoint := firstNonEmpty(wrapper.Endpoint, fallbackEndpoint)
	return body, "application/json", endpoint, wrapper.Source, wrapper.NodeID, wrapper.SourceID, firstNonEmpty(wrapper.ClientTaskID, wrapper.TaskID), wrapper.Prompt, wrapper.ChannelID, nil
}

func stripCanvasTaskMultipartFields(raw []byte, contentType string, normalizeImages bool) ([]byte, string, map[string]string, error) {
	_, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		return nil, "", nil, err
	}
	form, err := multipart.NewReader(bytes.NewReader(raw), params["boundary"]).ReadForm(256 << 20)
	if err != nil {
		return nil, "", nil, err
	}
	defer form.RemoveAll()
	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)
	meta := map[string]string{}
	for key, values := range form.Value {
		if strings.HasPrefix(key, "_canvas_") {
			if len(values) > 0 {
				meta[key] = values[0]
			}
			continue
		}
		for _, value := range values {
			_ = writer.WriteField(key, value)
		}
	}
	for key, files := range form.File {
		for _, header := range files {
			if err := writeCanvasTaskMultipartFile(writer, key, header, normalizeImages); err != nil {
				_ = writer.Close()
				return nil, "", nil, err
			}
		}
	}
	if err := writer.Close(); err != nil {
		return nil, "", nil, err
	}
	return buffer.Bytes(), writer.FormDataContentType(), meta, nil
}

func writeCanvasTaskMultipartFile(writer *multipart.Writer, field string, header *multipart.FileHeader, normalizeImage bool) error {
	file, err := header.Open()
	if err != nil {
		return err
	}
	defer file.Close()
	reader := io.Reader(file)
	mimeType, extension := "", ""
	if normalizeImage {
		buffered := bufio.NewReaderSize(file, 512)
		head, _ := buffered.Peek(512)
		mimeType, extension = canvasTaskImageType(head)
		reader = buffered
	}
	var part io.Writer
	if mimeType == "" {
		part, err = writer.CreateFormFile(field, header.Filename)
	} else {
		filename := strings.TrimSuffix(header.Filename, filepath.Ext(header.Filename))
		if filename == "" {
			filename = "reference"
		}
		partHeader := make(textproto.MIMEHeader)
		partHeader.Set("Content-Disposition", mime.FormatMediaType("form-data", map[string]string{"name": field, "filename": filename + extension}))
		partHeader.Set("Content-Type", mimeType)
		part, err = writer.CreatePart(partHeader)
	}
	if err != nil {
		return err
	}
	_, err = io.Copy(part, reader)
	return err
}

func canvasTaskImageType(data []byte) (string, string) {
	switch http.DetectContentType(data) {
	case "image/jpeg":
		return "image/jpeg", ".jpg"
	case "image/png":
		return "image/png", ".png"
	case "image/webp":
		return "image/webp", ".webp"
	default:
		return "", ""
	}
}

func readAIModelFromBody(body []byte, contentType string) string {
	if strings.HasPrefix(contentType, "multipart/form-data") {
		return readMultipartModel(body, contentType)
	}
	var payload struct {
		Model string `json:"model"`
	}
	_ = json.Unmarshal(body, &payload)
	return strings.TrimSpace(payload.Model)
}

func readWrappedTaskError(payload []byte) string {
	var root struct {
		Code  *int   `json:"code"`
		Msg   string `json:"msg"`
		Error any    `json:"error"`
		Data  any    `json:"data"`
	}
	if len(payload) == 0 || json.Unmarshal(payload, &root) != nil {
		return ""
	}
	if root.Code != nil && *root.Code != 0 {
		return firstNonEmpty(root.Msg, "AI 接口请求失败")
	}
	if root.Error != nil {
		if errMap, ok := root.Error.(map[string]any); ok {
			return firstNonEmpty(toStringSafe(errMap["message"]), toStringSafe(errMap["msg"]), toStringSafe(root.Error))
		}
		return toStringSafe(root.Error)
	}
	return ""
}

func imageBytesFromAIResponse(payload []byte) ([]byte, string, error) {
	candidates, err := imageCandidatesFromAIResponse(payload, "", false)
	if err != nil {
		return nil, "", err
	}
	for _, candidate := range candidates {
		data, mimeType, err := imageCandidateBytes(candidate)
		if err == nil && len(data) > 0 {
			return data, mimeType, nil
		}
	}
	return nil, "", errors.New("图片接口没有返回图片")
}

func imageURLsFromAIResponse(payload []byte, contentType string, collectAll bool, includeChatImages bool) ([]string, string, int64, error) {
	candidates, err := imageCandidatesFromAIResponse(payload, contentType, includeChatImages)
	if err != nil {
		return nil, "", 0, err
	}
	urls := make([]string, 0, len(candidates))
	seen := map[string]bool{}
	firstMimeType := ""
	var firstBytes int64
	for _, candidate := range candidates {
		url := candidate
		mimeType := ""
		var bytes int64
		if !strings.HasPrefix(candidate, "http://") && !strings.HasPrefix(candidate, "https://") {
			data, detectedMimeType, err := imageCandidateBytes(candidate)
			if err != nil || len(data) == 0 {
				continue
			}
			mimeType = detectedMimeType
			bytes = int64(len(data))
			if !strings.HasPrefix(candidate, "data:image/") {
				url = "data:" + mimeType + ";base64," + candidate
			}
		}
		if seen[url] {
			continue
		}
		seen[url] = true
		urls = append(urls, url)
		if len(urls) == 1 {
			firstMimeType = mimeType
			firstBytes = bytes
		}
		if !collectAll {
			return urls, firstMimeType, firstBytes, nil
		}
	}
	if len(urls) == 0 {
		return nil, "", 0, errors.New("图片接口没有返回图片")
	}
	return urls, firstMimeType, firstBytes, nil
}

type serverSentJSONEvent struct {
	name string
	data any
}

func imageCandidatesFromAIResponse(payload []byte, contentType string, includeChatImages bool) ([]string, error) {
	if !isServerSentEventResponse(payload, contentType) {
		var root any
		if err := json.Unmarshal(payload, &root); err != nil {
			return nil, err
		}
		return collectImageCandidates(root, 0, includeChatImages), nil
	}

	events, err := parseServerSentJSONEvents(payload)
	if err != nil {
		return nil, err
	}
	var candidates []string
	for index := len(events) - 1; index >= 0; index-- {
		event := events[index]
		encoded, _ := json.Marshal(event.data)
		if message := readWrappedTaskError(encoded); message != "" {
			return nil, errors.New(message)
		}
		if strings.EqualFold(event.name, "error") {
			return nil, errors.New("图片流式接口返回错误")
		}
		candidates = append(candidates, collectImageCandidates(event.data, 0, includeChatImages)...)
	}
	return candidates, nil
}

func isServerSentEventResponse(payload []byte, contentType string) bool {
	if strings.Contains(strings.ToLower(contentType), "text/event-stream") {
		return true
	}
	trimmed := bytes.TrimSpace(payload)
	return bytes.HasPrefix(trimmed, []byte("event:")) || bytes.HasPrefix(trimmed, []byte("data:"))
}

func parseServerSentJSONEvents(payload []byte) ([]serverSentJSONEvent, error) {
	normalized := strings.ReplaceAll(string(payload), "\r\n", "\n")
	events := make([]serverSentJSONEvent, 0)
	for _, block := range strings.Split(normalized, "\n\n") {
		name := ""
		dataLines := make([]string, 0)
		for _, line := range strings.Split(block, "\n") {
			switch {
			case strings.HasPrefix(line, "event:"):
				name = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			case strings.HasPrefix(line, "data:"):
				dataLines = append(dataLines, strings.TrimPrefix(strings.TrimPrefix(line, "data:"), " "))
			}
		}
		data := strings.TrimSpace(strings.Join(dataLines, "\n"))
		if data == "" || data == "[DONE]" {
			continue
		}
		var decoded any
		if err := json.Unmarshal([]byte(data), &decoded); err != nil {
			return nil, err
		}
		events = append(events, serverSentJSONEvent{name: name, data: decoded})
	}
	if len(events) == 0 {
		return nil, errors.New("图片流式接口没有返回可解析事件")
	}
	return events, nil
}

func collectImageCandidates(value any, depth int, includeChatImages bool) []string {
	if depth > 7 || value == nil {
		return nil
	}
	switch typed := value.(type) {
	case string:
		text := strings.TrimSpace(typed)
		if strings.HasPrefix(text, "http://") || strings.HasPrefix(text, "https://") || strings.HasPrefix(text, "data:image/") || looksLikeBase64(text) {
			return []string{text}
		}
	case []any:
		var result []string
		for _, item := range typed {
			result = append(result, collectImageCandidates(item, depth+1, includeChatImages)...)
		}
		return result
	case map[string]any:
		if thought, _ := typed["thought"].(bool); thought && typed["inlineData"] != nil {
			return nil
		}
		keys := []string{"url", "b64_json", "partial_image_b64", "image_url", "image", "image_data", "base64", "inlineData", "parts", "content", "candidates", "result", "response", "data", "output"}
		if includeChatImages {
			keys = append(keys, "choices", "message", "images")
		}
		var result []string
		for _, key := range keys {
			result = append(result, collectImageCandidates(typed[key], depth+1, includeChatImages)...)
		}
		return result
	}
	return nil
}

func imageCandidateBytes(value string) ([]byte, string, error) {
	if strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "https://") {
		response, err := http.Get(value)
		if err != nil {
			return nil, "", err
		}
		defer response.Body.Close()
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			return nil, "", errors.New(response.Status)
		}
		data, err := io.ReadAll(io.LimitReader(response.Body, 32*1024*1024))
		if err != nil {
			return nil, "", err
		}
		mimeType := response.Header.Get("Content-Type")
		if !strings.HasPrefix(mimeType, "image/") {
			mimeType = generatedImageMIME(data)
		}
		return data, strings.Split(mimeType, ";")[0], nil
	}
	if strings.HasPrefix(value, "data:image/") {
		parts := strings.SplitN(value, ",", 2)
		if len(parts) != 2 {
			return nil, "", errors.New("无效图片 data url")
		}
		mimeType := strings.TrimPrefix(strings.Split(strings.TrimPrefix(parts[0], "data:"), ";")[0], " ")
		data, err := base64.StdEncoding.DecodeString(parts[1])
		return data, mimeType, err
	}
	data, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return nil, "", err
	}
	return data, generatedImageMIME(data), nil
}

func generatedImageMIME(data []byte) string {
	mimeType := http.DetectContentType(data)
	if strings.HasPrefix(mimeType, "text/") {
		var root struct {
			XMLName xml.Name `xml:"http://www.w3.org/2000/svg svg"`
		}
		if xml.Unmarshal(data, &root) == nil {
			return "image/svg+xml"
		}
	}
	return mimeType
}

func imageSize(data []byte) (int, int) {
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return 0, 0
	}
	return config.Width, config.Height
}

func taskTime() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}

func readCanvasTaskSources(r *http.Request) []string {
	values := r.URL.Query()["source"]
	result := make([]string, 0, len(values))
	for _, value := range values {
		for _, item := range strings.Split(value, ",") {
			if strings.TrimSpace(item) != "" {
				result = append(result, strings.TrimSpace(item))
			}
		}
	}
	return result
}

// persistCanvasImages 把上游返回的图片统一落成自己的可访问地址。
//
// 上游的返回形态不固定，三种都要兜住：
//   - data:image/...;base64 内联图：必须转存，否则几 MB 的字符串会撑爆记录；
//   - 可访问的图片 URL：转存到自己的存储，避免上游图床过期或限速后图片失效；
//   - 拉不动的 URL：保留原地址，至少前端还能尝试直连。
//
// 任何一步失败都保留原值——宁可记录大一点或依赖上游图床，
// 也不要丢掉用户已经生成出来的图片。
func persistCanvasImages(ctx context.Context, urls []string) ([]string, error) {
	result := make([]string, 0, len(urls))
	var lastErr error
	for index, url := range urls {
		trimmed := strings.TrimSpace(url)
		lowered := strings.ToLower(trimmed)
		switch {
		case strings.HasPrefix(lowered, "data:"):
			uploaded, err := uploadInlineMedia(ctx, trimmed)
			if err != nil {
				log.Printf("canvas image inline persist failed: index=%d err=%v", index, err)
				lastErr = err
				continue
			}
			result = append(result, uploaded)
		case strings.HasPrefix(lowered, "http://") || strings.HasPrefix(lowered, "https://"):
			uploaded, err := persistRemoteCanvasImage(ctx, trimmed)
			if err != nil {
				log.Printf("canvas image remote persist failed: index=%d url=%s err=%v", index, trimmed, err)
				lastErr = err
				continue
			}
			result = append(result, uploaded)
		default:
			lastErr = fmt.Errorf("无法识别的图片地址")
		}
	}
	if len(result) == 0 {
		if lastErr == nil {
			lastErr = fmt.Errorf("上游没有返回可用的图片")
		}
		return nil, lastErr
	}
	return result, nil
}

// persistRemoteCanvasImage 下载上游图片并转存到自己的存储。
func persistRemoteCanvasImage(ctx context.Context, url string) (string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	request.Header.Set("User-Agent", "Mozilla/5.0 (compatible; infinite-canvas)")
	response, err := service.SafeProxyHTTPClient().Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", fmt.Errorf("下载图片失败: %s", response.Status)
	}
	contentType := response.Header.Get("Content-Type")
	// 上游常见返回数量上限；超出的图不转存，保留原地址。
	const maxCanvasImageBytes = 32 << 20
	data, err := io.ReadAll(io.LimitReader(response.Body, maxCanvasImageBytes))
	if err != nil {
		return "", err
	}
	if len(data) == 0 {
		return "", fmt.Errorf("下载图片为空")
	}
	if !strings.HasPrefix(strings.ToLower(contentType), "image/") {
		contentType = http.DetectContentType(data)
	}
	if !strings.HasPrefix(strings.ToLower(contentType), "image/") {
		return "", fmt.Errorf("响应不是图片: %s", contentType)
	}
	extension := ""
	if extensions, mimeErr := mime.ExtensionsByType(contentType); mimeErr == nil && len(extensions) > 0 {
		extension = extensions[0]
	}
	filename := fmt.Sprintf("canvas-image-%d%s", time.Now().UnixNano(), extension)
	return uploadVideoMediaBytes(ctx, filename, contentType, data)
}
