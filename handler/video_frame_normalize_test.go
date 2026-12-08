package handler

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/textproto"
	"testing"
)

func buildFrameTestForm(t *testing.T, fields map[string]string) ([]byte, string) {
	t.Helper()
	buffer := &bytes.Buffer{}
	writer := multipart.NewWriter(buffer)
	for name, value := range fields {
		part, err := writer.CreateFormField(name)
		if err != nil {
			t.Fatalf("create field %s: %v", name, err)
		}
		if _, err := part.Write([]byte(value)); err != nil {
			t.Fatalf("write field %s: %v", name, err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	return buffer.Bytes(), writer.FormDataContentType()
}

// 没有首尾帧时必须原样返回请求体和 Content-Type，
// 否则调用方会把 multipart 当成 JSON 发出去，上游读不到 model。
func TestNormalizeKeepsContentTypeWithoutFrames(t *testing.T) {
	body, contentType := buildFrameTestForm(t, map[string]string{"model": "cmb-minimax-h3", "prompt": "hello"})

	out, outType, err := normalizeCanvasFrameFields(body, contentType)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if outType != contentType {
		t.Fatalf("content type changed: want %q got %q", contentType, outType)
	}
	if !bytes.Equal(out, body) {
		t.Fatal("body mutated although no frame field present")
	}
}

// 首帧应转成 input_reference，尾帧丢弃。
func TestNormalizeConvertsFirstFrameAndDropsLast(t *testing.T) {
	buffer := &bytes.Buffer{}
	writer := multipart.NewWriter(buffer)
	_ = writer.WriteField("model", "sora")
	_ = writer.WriteField("first_frame_url", "https://example.com/a.png")
	_ = writer.WriteField("last_frame_url", "https://example.com/b.png")
	_ = writer.Close()

	out, outType, err := normalizeCanvasFrameFields(buffer.Bytes(), writer.FormDataContentType())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if outType == "" {
		t.Fatal("content type lost after rewriting")
	}

	fields := map[string]string{}
	boundary := outType[len("multipart/form-data; boundary="):]
	form := multipart.NewReader(bytes.NewReader(out), boundary)
	for {
		part, err := form.NextPart()
		if err != nil {
			break
		}
		value, _ := io.ReadAll(part)
		fields[part.FormName()] = string(value)
	}

	if fields["first_frame_url"] != "" {
		t.Fatal("first_frame_url should be renamed")
	}
	if fields["input_reference"] != "https://example.com/a.png" {
		t.Fatalf("input_reference not set: %q", fields["input_reference"])
	}
	if _, ok := fields["last_frame_url"]; ok {
		t.Fatal("last_frame_url should be dropped")
	}
	if fields["model"] != "sora" {
		t.Fatalf("model lost: %q", fields["model"])
	}
}

// header 里带 Content-Type 时保证分段仍可被解析。
func TestNormalizeKeepsPartHeaders(t *testing.T) {
	buffer := &bytes.Buffer{}
	writer := multipart.NewWriter(buffer)
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", `form-data; name="model"`)
	part, _ := writer.CreatePart(header)
	_, _ = part.Write([]byte("demo-model"))
	_ = writer.Close()

	out, outType, err := normalizeCanvasFrameFields(buffer.Bytes(), writer.FormDataContentType())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if outType == "" || len(out) == 0 {
		t.Fatal("request body or type lost")
	}
}

// 参考视频与参考音频上游不认识，必须丢弃，否则整个请求会被拒。
func TestNormalizeDropsReferenceVideoAndAudio(t *testing.T) {
	buffer := &bytes.Buffer{}
	writer := multipart.NewWriter(buffer)
	_ = writer.WriteField("model", "sora")
	_ = writer.WriteField("input_reference[]", "https://example.com/img.png")
	_ = writer.WriteField("video_reference[]", "https://example.com/v.mp4")
	_ = writer.WriteField("audio_reference[]", "https://example.com/a.mp3")
	_ = writer.Close()

	out, outType, err := normalizeCanvasFrameFields(buffer.Bytes(), writer.FormDataContentType())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	fields := map[string]string{}
	boundary := outType[len("multipart/form-data; boundary="):]
	form := multipart.NewReader(bytes.NewReader(out), boundary)
	for {
		part, readErr := form.NextPart()
		if readErr != nil {
			break
		}
		value, _ := io.ReadAll(part)
		fields[part.FormName()] = string(value)
	}

	if _, ok := fields["video_reference[]"]; ok {
		t.Fatal("video_reference should be dropped")
	}
	if _, ok := fields["audio_reference[]"]; ok {
		t.Fatal("audio_reference should be dropped")
	}
	if fields["input_reference[]"] != "" {
		t.Fatal("input_reference[] should be renamed to input_reference")
	}
	if fields["input_reference"] != "https://example.com/img.png" {
		t.Fatalf("input_reference not carried over: %q", fields["input_reference"])
	}
	if fields["model"] != "sora" {
		t.Fatalf("model lost: %q", fields["model"])
	}
}
