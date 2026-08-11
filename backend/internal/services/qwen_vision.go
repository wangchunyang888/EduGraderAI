package services

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"edugraderai/backend/internal/config"
	"edugraderai/backend/internal/models"
)

type qwenVisionItem struct {
	QuestionNo       int     `json:"questionNo"`
	RecognizedAnswer string  `json:"recognizedAnswer"`
	Confidence       float64 `json:"confidence"`
	Status           string  `json:"status"`
}

type qwenVisionPayload struct {
	Items             []qwenVisionItem `json:"items"`
	OverallConfidence float64          `json:"overallConfidence"`
}

const defaultDashScopeV1 = "https://dashscope.aliyuncs.com/compatible-mode/v1"

// normalizeQwenBaseURL 去掉末尾 /，并纠正误填的完整 chat/completions 路径。
func normalizeQwenBaseURL(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimSuffix(s, "/")
	if s == "" {
		return defaultDashScopeV1
	}
	// 用户把完整 URL 填进 base_url 时，只保留到 /v1
	if idx := strings.Index(s, "/chat/completions"); idx >= 0 {
		s = strings.TrimSuffix(s[:idx], "/")
	}
	// 部分控制台给的是 api-openai/v1/.../chat/completions，统一成 compatible-mode/v1
	if strings.Contains(s, "api-openai") && !strings.Contains(s, "compatible-mode") {
		return defaultDashScopeV1
	}
	return s
}

func dashScopeChatCompletionsURL(base string) string {
	base = strings.TrimSuffix(base, "/")
	if strings.HasSuffix(base, "/chat/completions") {
		return base
	}
	return base + "/chat/completions"
}

func resolveImagePath(uploadRoot, fileURL string) string {
	p := strings.TrimPrefix(fileURL, "/")
	p = filepath.FromSlash(p)
	if _, err := os.Stat(p); err == nil {
		return p
	}
	if uploadRoot != "" {
		joined := filepath.Join(uploadRoot, strings.TrimPrefix(p, uploadRoot+string(filepath.Separator)))
		if _, err := os.Stat(joined); err == nil {
			return joined
		}
	}
	return p
}

// RecognizeHomeworkImage calls DashScope compatible-mode vision API.
func RecognizeHomeworkImage(uploadRoot, fileURL string, questions []models.HomeworkQuestion, cfg config.QwenConfig) ([]qwenVisionItem, float64, error) {
	if cfg.APIKey == "" {
		return nil, 0, fmt.Errorf("qwen api_key is empty")
	}
	model := cfg.Model
	if model == "" {
		model = "qwen-vl-plus"
	}
	baseURL := normalizeQwenBaseURL(cfg.BaseURL)
	timeout := time.Duration(cfg.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 60 * time.Second
	}

	path := resolveImagePath(uploadRoot, fileURL)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, 0, fmt.Errorf("read image file %s: %w", path, err)
	}

	mime := "image/jpeg"
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png":
		mime = "image/png"
	case ".webp":
		mime = "image/webp"
	case ".gif":
		mime = "image/gif"
	}
	dataURI := fmt.Sprintf("data:%s;base64,%s", mime, base64.StdEncoding.EncodeToString(data))

	var qLines strings.Builder
	for _, q := range questions {
		summary := q.QuestionContent
		if len([]rune(summary)) > 80 {
			summary = string([]rune(summary)[:80]) + "…"
		}
		qLines.WriteString(fmt.Sprintf("- 题号 %d，题型 %s，题干摘要：%s\n", q.QuestionNo, q.QuestionType, summary))
	}

	systemPrompt := `你是作业答题卡识别助手。根据图片识别每道题的学生手写或填涂答案。
只输出 JSON，不要 markdown，不要解释。格式：
{"items":[{"questionNo":1,"recognizedAnswer":"...","confidence":0.95,"status":"matched"}],"overallConfidence":0.88}
status 取值：matched、low_confidence、unmatched。confidence>=0.8 为 matched；0.6-0.8 为 low_confidence；<0.6 为 unmatched。
无法识别的题 recognizedAnswer 可为空字符串。`

	userText := fmt.Sprintf("作业共有以下题目（按题号对齐，不要输出标准答案）：\n%s\n请识别图片中各题答案。", qLines.String())

	body := map[string]interface{}{
		"model": model,
		"messages": []map[string]interface{}{
			{"role": "system", "content": systemPrompt},
			{
				"role": "user",
				"content": []map[string]interface{}{
					{"type": "text", "text": userText},
					{"type": "image_url", "image_url": map[string]string{"url": dataURI}},
				},
			},
		},
		"temperature": 0.1,
	}
	rawBody, _ := json.Marshal(body)

	req, err := http.NewRequest(http.MethodPost, dashScopeChatCompletionsURL(baseURL), bytes.NewReader(rawBody))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)

	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	respBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, 0, fmt.Errorf("qwen api http %d: %s", resp.StatusCode, truncate(string(respBytes), 500))
	}

	var chatResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBytes, &chatResp); err != nil {
		return nil, 0, fmt.Errorf("parse qwen response: %w", err)
	}
	if len(chatResp.Choices) == 0 {
		return nil, 0, fmt.Errorf("qwen empty choices")
	}
	content := extractJSON(strings.TrimSpace(chatResp.Choices[0].Message.Content))

	var parsed qwenVisionPayload
	if err := json.Unmarshal([]byte(content), &parsed); err != nil {
		return nil, 0, fmt.Errorf("parse vision json: %w; raw=%s", err, truncate(content, 300))
	}
	if len(parsed.Items) == 0 {
		return nil, 0, fmt.Errorf("qwen returned no items")
	}

	out := make([]qwenVisionItem, 0, len(parsed.Items))
	var sum float64
	for _, it := range parsed.Items {
		conf := it.Confidence
		status := it.Status
		if status == "" {
			switch {
			case conf >= 0.8:
				status = "matched"
			case conf >= 0.6:
				status = "low_confidence"
			default:
				status = "unmatched"
			}
		}
		sum += conf
		out = append(out, qwenVisionItem{
			QuestionNo:       it.QuestionNo,
			RecognizedAnswer: it.RecognizedAnswer,
			Confidence:       conf,
			Status:           status,
		})
	}
	avg := parsed.OverallConfidence
	if avg <= 0 && len(out) > 0 {
		avg = sum / float64(len(out))
	}
	return out, avg, nil
}

func extractJSON(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	s = strings.TrimSpace(s)
	re := regexp.MustCompile(`(?s)\{.*\}`)
	if m := re.FindString(s); m != "" {
		return m
	}
	return s
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// MapVisionItemsToAPI maps questionNo to questionId for API response.
func MapVisionItemsToAPI(items []qwenVisionItem, questions []models.HomeworkQuestion) []map[string]interface{} {
	qByNo := map[int]models.HomeworkQuestion{}
	for _, q := range questions {
		qByNo[q.QuestionNo] = q
	}
	seen := map[int]bool{}
	result := make([]map[string]interface{}, 0, len(questions))
	for _, it := range items {
		qid := uint(0)
		if q, ok := qByNo[it.QuestionNo]; ok {
			qid = q.ID
		}
		seen[it.QuestionNo] = true
		result = append(result, map[string]interface{}{
			"questionNo":       it.QuestionNo,
			"questionId":       qid,
			"recognizedAnswer": it.RecognizedAnswer,
			"confidence":       it.Confidence,
			"status":           it.Status,
		})
	}
	for _, q := range questions {
		if seen[q.QuestionNo] {
			continue
		}
		result = append(result, map[string]interface{}{
			"questionNo":       q.QuestionNo,
			"questionId":       q.ID,
			"recognizedAnswer": "",
			"confidence":       0,
			"status":           "unmatched",
		})
	}
	return result
}