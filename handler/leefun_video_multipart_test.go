package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"testing"
)

func buildVideoForm(t *testing.T, fields map[string]string) ([]byte, string) {
	t.Helper()

	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)
	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			t.Fatalf("写入字段 %s 失败: %v", key, err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("关闭表单失败: %v", err)
	}
	return buffer.Bytes(), writer.FormDataContentType()
}

func TestConvertLeeFunMultipartVideoMapsFields(t *testing.T) {
	body, contentType := buildVideoForm(t, map[string]string{
		"model":           "cmb-seedance-2.0",
		"prompt":          "低角度缓慢推镜",
		"seconds":         "5",
		"aspect_ratio":    "16:9",
		"first_frame_url": "https://cdn.example/first.jpg",
		"last_frame_url":  "https://cdn.example/last.jpg",
		"generate_audio":  "true",
	})

	converted, convertedType, err := convertLeeFunMultipartVideo(context.Background(), body, contentType)
	if err != nil {
		t.Fatalf("转换失败: %v", err)
	}
	if convertedType != "application/json" {
		t.Fatalf("content-type = %q, 期望 application/json", convertedType)
	}

	var payload map[string]any
	if err := json.Unmarshal(converted, &payload); err != nil {
		t.Fatalf("输出不是合法 JSON: %v", err)
	}

	if payload["model"] != "cmb-seedance-2.0" {
		t.Errorf("model = %v", payload["model"])
	}
	if payload["prompt"] != "低角度缓慢推镜" {
		t.Errorf("prompt = %v", payload["prompt"])
	}
	if payload["aspect_ratio"] != "16:9" {
		t.Errorf("aspect_ratio = %v", payload["aspect_ratio"])
	}

	// 数值字段必须转成 JSON 数字，否则上游按 JSON 解析会报类型错误
	if seconds, ok := payload["seconds"].(float64); !ok || seconds != 5 {
		t.Errorf("seconds = %v (%T), 期望数字 5", payload["seconds"], payload["seconds"])
	}

	if payload["generate_audio"] != true {
		t.Errorf("generate_audio = %v, 期望布尔 true", payload["generate_audio"])
	}

	// 首尾帧必须落到 LeeFun 的 first_frame / last_frame 字段名
	if payload["first_frame"] != "https://cdn.example/first.jpg" {
		t.Errorf("first_frame = %v", payload["first_frame"])
	}
	if payload["last_frame"] != "https://cdn.example/last.jpg" {
		t.Errorf("last_frame = %v", payload["last_frame"])
	}
	if _, exists := payload["first_frame_url"]; exists {
		t.Errorf("first_frame_url 不应出现在输出里")
	}
}

func TestConvertLeeFunMultipartVideoCollectsUrlArrays(t *testing.T) {
	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)
	if err := writer.WriteField("model", "cmb-seedance-2.0"); err != nil {
		t.Fatal(err)
	}
	// 文本形式的参考图 URL 也要进 images 数组
	for _, url := range []string{"https://cdn.example/a.jpg", "https://cdn.example/b.jpg"} {
		if err := writer.WriteField("input_reference[]", url); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.WriteField("video_reference[]", "https://cdn.example/c.mp4"); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	converted, _, err := convertLeeFunMultipartVideo(context.Background(), buffer.Bytes(), writer.FormDataContentType())
	if err != nil {
		t.Fatalf("转换失败: %v", err)
	}

	var payload map[string]any
	if err := json.Unmarshal(converted, &payload); err != nil {
		t.Fatalf("输出不是合法 JSON: %v", err)
	}

	images, ok := payload["images"].([]any)
	if !ok || len(images) != 2 {
		t.Fatalf("images = %v, 期望 2 项", payload["images"])
	}
	if images[0] != "https://cdn.example/a.jpg" {
		t.Errorf("images[0] = %v", images[0])
	}

	videos, ok := payload["videos"].([]any)
	if !ok || len(videos) != 1 {
		t.Fatalf("videos = %v, 期望 1 项", payload["videos"])
	}
}

func TestConvertLeeFunMultipartVideoPassesThroughJson(t *testing.T) {
	original := []byte(`{"model":"cmb-seedance-2.0","prompt":"x"}`)

	converted, convertedType, err := convertLeeFunMultipartVideo(context.Background(), original, "application/json")
	if err != nil {
		t.Fatalf("非表单请求不应报错: %v", err)
	}
	if convertedType != "application/json" {
		t.Fatalf("content-type 被改动为 %q", convertedType)
	}
	if !bytes.Equal(converted, original) {
		t.Fatalf("非表单请求应原样返回")
	}
}

func TestConvertLeeFunMultipartVideoRejectsMissingModel(t *testing.T) {
	body, contentType := buildVideoForm(t, map[string]string{"prompt": "没有 model"})

	_, _, err := convertLeeFunMultipartVideo(context.Background(), body, contentType)
	if err == nil {
		t.Fatal("缺少 model 时应当报错")
	}
}