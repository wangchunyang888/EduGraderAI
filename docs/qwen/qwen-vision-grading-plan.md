# Qwen Vision Grading Plan / 千问图片识别批改方案

[English](#english) | [中文](#中文)

---

## English

### 0. Document Purpose

This document records the implemented Qwen vision recognition workflow for EduGraderAI. It complements [`PRD.md`](../PRD.md), which describes the product scope and demo scenarios, and [`README.md`](../../README.md), which describes setup and runtime usage.

The purpose of this document is technical traceability: configuration, APIs, data fields, recognition boundaries, grading boundaries, implemented behavior, and known V2 candidates.

Related implementation:

- Backend: `backend/internal/services/qwen_vision.go`
- Backend handlers: `handlers/ai.go`, `handlers/student.go`
- Student submission endpoint: `submit-by-recognition`
- Frontend page: `StudentUploadHomeworkPage.tsx`

### 1. Core Principle

Qwen vision is only responsible for:

```text
homework image → structured JSON answers
```

Final grading is not decided directly by the vision model. Rule-based grading remains in `grading.go`, and uncertain results are routed to teacher review.

### 2. Implemented MVP Flow

| Step | Description |
|------|-------------|
| Upload | `POST /api/files/upload` creates a `files` record. `ocr_status` defaults to `pending`. |
| Recognize | `POST /api/ai/qwen/recognize-homework-image` with body `{ fileId, homeworkId }`. |
| Confirm and submit | `POST /api/student/homeworks/:id/submit-by-recognition` with body `{ fileId, answers[] }`. |
| Model API | DashScope OpenAI-compatible `POST {base_url}/chat/completions`; image is sent as a Base64 data URI. |
| No API key | If `use_mock_when_no_key: true`, the backend uses mock recognition. |
| Low confidence | If a question has `recognitionConfidence < 0.80` and was originally `auto_pass`, it is upgraded to `need_review`. |
| Teacher review | Image submissions keep the related `fileId`; teachers can view the original homework image during review. |

End-to-end workflow:

```text
Published homework
→ Student uploads an image
→ Backend calls recognize-homework-image
→ Backend updates files.ocr_*
→ Frontend shows editable recognized answers
→ Student confirms and submits
→ GradingService grades deterministic answers
→ Teacher reviews need_review items
→ Teacher publishes scores
→ Student submits corrections if needed
```

Students must confirm or edit recognized answers before final submission.

### 3. Configuration

Example configuration in `backend/config/config.yaml`:

```yaml
qwen:
  api_key: ""
  base_url: "https://dashscope.aliyuncs.com/compatible-mode/v1"
  model: "qwen-vl-max"
  use_mock_when_no_key: true
  timeout_seconds: 60
```

Environment variables:

- `QWEN_API_KEY`
- `QWEN_BASE_URL`
- `QWEN_MODEL`

Notes:

- Do not commit a real API key.
- `base_url` should only point to the `/v1` compatible-mode root.
- If `model` is empty, the backend default is `qwen-vl-plus`.

### 4. Responsibility Boundary

| Qwen vision | EduGraderAI system |
|-------------|--------------------|
| Extract question numbers and handwritten / selected answers from images. | Authentication, API call orchestration, JSON parsing, question mapping. |
| Return `items` and `overallConfidence`. | Rule-based grading, workflow state management, score publishing, corrections, and grading logs. |

The real prompt path only sends question number, question type, and a short question summary. It does not send standard answers to the model.

### 5. Data Model Notes

The `files` table stores recognition state and results.

| Field | Meaning |
|-------|---------|
| `ocr_status` | `pending` → `success` / `failed`; there is no separate `processing` state in the MVP. |
| `ocr_provider` | `qwen` |
| `ocr_confidence` | Overall confidence for the recognition run. |
| `ocr_result_json` | Snapshot of mapped recognition items. |
| `ocr_error_message` | Recognition failure message. |
| `related_type` / `related_id` | Set to the related homework after successful recognition. |

Expected model JSON:

```json
{
  "items": [
    {
      "questionNo": 1,
      "recognizedAnswer": "B",
      "confidence": 0.95,
      "status": "matched"
    }
  ],
  "overallConfidence": 0.88
}
```

`extractJSON` can handle responses wrapped in a markdown `json` code fence.

Recognition item status:

| Status | Meaning | Backend fallback rule if missing |
|--------|---------|----------------------------------|
| `matched` | The answer is usable. | `confidence >= 0.8` |
| `low_confidence` | Manual confirmation is recommended. | `0.6 <= confidence < 0.8` |
| `unmatched` | Recognition is poor or missing. | `confidence < 0.6` |

Question mapping behavior in `MapVisionItemsToAPI`:

- Missing questions are filled from the homework question list with an empty answer and `unmatched` status.
- If a recognized question number cannot be mapped to the homework, `questionId` is set to `0`, and the frontend must let the student correct it manually.

### 6. APIs

Upload:

```http
POST /api/files/upload
Authorization: Bearer <token>
Content-Type: multipart/form-data
```

Recognize:

```http
POST /api/ai/qwen/recognize-homework-image
Content-Type: application/json

{ "fileId": 1, "homeworkId": 1 }
```

The recognition response includes:

- `items[]`
- `questionNo`
- `questionId`
- `recognizedAnswer`
- `confidence`
- `status`
- `confidence` for the overall recognition result
- `mock` to indicate whether mock recognition was used

Submit recognized answers:

```http
POST /api/student/homeworks/{homeworkId}/submit-by-recognition
Content-Type: application/json

{
  "fileId": 1,
  "answers": [
    {
      "questionId": 101,
      "studentAnswer": "B",
      "source": "qwen_recognized",
      "recognitionConfidence": 0.98
    }
  ]
}
```

Deprecated design paths should not be used:

- `.../upload-image`
- `.../recognize-image`
- `.../submit-recognized-answers`

Use `backend/postman/` and `backend/api-test.http` for local API debugging.

### 7. Runtime Details

| Item | Description |
|------|-------------|
| URL construction | `normalizeQwenBaseURL` appends `/chat/completions` and avoids duplicated paths. |
| Image input | `resolveImagePath` reads the local `fileUrl` and converts it to `data:{mime};base64,...`. |
| Timeout | Controlled by `timeout_seconds`; default is 60 seconds. |
| Prompt | See the `systemPrompt` constant in `qwen_vision.go`. |

### 8. Error Handling and Frontend Behavior

| Scenario | Behavior |
|----------|----------|
| No API key and mock enabled | Returns `mock: true`; no external API call is made. |
| No API key and mock disabled | Returns HTTP 500 with a configuration error. |
| API call or JSON parsing failure | Sets `ocr_status=failed` and returns HTTP 500. |
| Homework not published or student not in class | Returns HTTP 400 / 403. |

Frontend pages:

- Student image submission: `/student/homeworks/:id/upload`
- Teacher review: `/teacher/submissions/:id/review`

If recognition fails, the student can switch to online answering.

### 9. Acceptance Status and V2 Candidates

| Acceptance item | Status |
|-----------------|--------|
| Upload → Qwen / mock → editable answer table → submit → rule-based grading → review / publish / correction | Done |
| Low confidence routes to `need_review` | Done; frontend status display and backend `0.80` threshold are implemented. |
| Recognition token usage and duration written into `ai_grading_logs` | Not implemented. |

V2 candidates:

- Expand the prompt and `ocr_result_json` schema.
- Write recognition request / response metrics into `ai_grading_logs`.
- Add an explicit `processing` state.
- Support teacher-side upload and multi-image submissions.
- Block submission when overall confidence is too low.
- Add a second LLM pass for short-answer suggestions only, still separated from final scoring authority.

### 10. Conclusion

The MVP has closed the loop:

```text
Qwen VL or mock recognition
→ student confirmation
→ rule-based grading
→ teacher review
```

API names and fields in this document should follow the implemented backend. Product-level positioning remains in [`PRD.md`](../PRD.md).

---

## 中文

### 0. 文档目的

本文档记录 EduGraderAI 中已实现的千问图片识别批改链路。它是 [`PRD.md`](../PRD.md) 的技术补充：`PRD.md` 说明产品边界和演示场景，[`README.md`](../../README.md) 说明安装、运行和演示账号。

这份文档的作用是保留技术可追溯信息：配置、接口、数据字段、识别边界、批改边界、已实现行为，以及后续 V2 候选项。

关联实现：

- 后端服务：`backend/internal/services/qwen_vision.go`
- 后端处理器：`handlers/ai.go`、`handlers/student.go`
- 学生图片识别提交接口：`submit-by-recognition`
- 前端页面：`StudentUploadHomeworkPage.tsx`

### 1. 核心原则

千问图片识别只负责：

```text
作业图片 → 结构化 JSON 答案
```

最终给分不由视觉模型直接决定。规则批改仍在 `grading.go` 中完成，不确定结果进入教师复核。

### 2. MVP 已实现流程

| 环节 | 说明 |
|------|------|
| 上传 | `POST /api/files/upload` 创建 `files` 记录，`ocr_status` 默认 `pending`。 |
| 识图 | `POST /api/ai/qwen/recognize-homework-image`，请求体为 `{ fileId, homeworkId }`。 |
| 确认提交 | `POST /api/student/homeworks/:id/submit-by-recognition`，请求体为 `{ fileId, answers[] }`。 |
| 模型接口 | DashScope OpenAI 兼容接口 `POST {base_url}/chat/completions`；图片以 Base64 data URI 发送。 |
| 无 API Key | 若 `use_mock_when_no_key: true`，后端使用 Mock 识别。 |
| 低置信 | 单题 `recognitionConfidence < 0.80` 且原本批改状态为 `auto_pass` 时，升级为 `need_review`。 |
| 教师复核 | 图片提交会关联 `fileId`；教师复核时可查看作业原图。 |

端到端流程：

```text
已发布作业
→ 学生上传图片
→ 后端调用 recognize-homework-image
→ 后端更新 files.ocr_*
→ 前端展示可编辑的识别答案表格
→ 学生确认并提交
→ GradingService 批改确定性答案
→ 教师复核 need_review 项
→ 教师发布成绩
→ 学生按需提交订正
```

学生必须先核对或修改识别结果，再进行最终提交。

### 3. 配置

`backend/config/config.yaml` 配置示例：

```yaml
qwen:
  api_key: ""
  base_url: "https://dashscope.aliyuncs.com/compatible-mode/v1"
  model: "qwen-vl-max"
  use_mock_when_no_key: true
  timeout_seconds: 60
```

环境变量：

- `QWEN_API_KEY`
- `QWEN_BASE_URL`
- `QWEN_MODEL`

注意：

- 不要提交真实 API Key。
- `base_url` 只填写到兼容模式 `/v1` 根路径。
- 如果 `model` 为空，后端默认使用 `qwen-vl-plus`。

### 4. 职责边界

| 千问图片识别 | EduGraderAI 系统 |
|-------------|------------------|
| 从图片中抽取题号和手写 / 填涂答案。 | 鉴权、调 API、解析 JSON、题号映射。 |
| 返回 `items` 和 `overallConfidence`。 | 规则批改、流程状态管理、成绩发布、订正和批改日志。 |

真实调用路径下，Prompt 只发送题号、题型和简短题干摘要，不发送标准答案。

### 5. 数据模型说明

`files` 表保存识别状态和结果。

| 字段 | 含义 |
|------|------|
| `ocr_status` | `pending` → `success` / `failed`；MVP 没有单独的 `processing` 状态。 |
| `ocr_provider` | `qwen` |
| `ocr_confidence` | 本次识别的整体置信度。 |
| `ocr_result_json` | 映射后的识别结果快照。 |
| `ocr_error_message` | 识别失败原因。 |
| `related_type` / `related_id` | 识图成功后关联到对应作业。 |

模型约定 JSON：

```json
{
  "items": [
    {
      "questionNo": 1,
      "recognizedAnswer": "B",
      "confidence": 0.95,
      "status": "matched"
    }
  ],
  "overallConfidence": 0.88
}
```

`extractJSON` 可以处理被 markdown `json` 代码块包裹的响应。

识别项状态：

| 状态 | 含义 | 模型未返回时的后端补全规则 |
|------|------|------------------------------|
| `matched` | 可采纳。 | `confidence >= 0.8` |
| `low_confidence` | 建议人工确认。 | `0.6 <= confidence < 0.8` |
| `unmatched` | 识别较差或未识别。 | `confidence < 0.6` |

`MapVisionItemsToAPI` 的题号映射行为：

- 对作业题目中缺失的识别项，补为空答案和 `unmatched` 状态。
- 如果识别出的题号无法映射到本次作业，`questionId` 设置为 `0`，前端需要允许学生手动修正。

### 6. 接口

上传：

```http
POST /api/files/upload
Authorization: Bearer <token>
Content-Type: multipart/form-data
```

识图：

```http
POST /api/ai/qwen/recognize-homework-image
Content-Type: application/json

{ "fileId": 1, "homeworkId": 1 }
```

识图响应包含：

- `items[]`
- `questionNo`
- `questionId`
- `recognizedAnswer`
- `confidence`
- `status`
- 整体识别结果的 `confidence`
- 表示是否使用 Mock 的 `mock`

提交识别答案：

```http
POST /api/student/homeworks/{homeworkId}/submit-by-recognition
Content-Type: application/json

{
  "fileId": 1,
  "answers": [
    {
      "questionId": 101,
      "studentAnswer": "B",
      "source": "qwen_recognized",
      "recognitionConfidence": 0.98
    }
  ]
}
```

以下早期设计路径已废弃，不应继续使用：

- `.../upload-image`
- `.../recognize-image`
- `.../submit-recognized-answers`

本地接口调试可参考 `backend/postman/` 和 `backend/api-test.http`。

### 7. 运行细节

| 项 | 说明 |
|----|------|
| URL 构造 | `normalizeQwenBaseURL` 追加 `/chat/completions`，并避免重复路径。 |
| 图片输入 | `resolveImagePath` 读取本地 `fileUrl`，转换为 `data:{mime};base64,...`。 |
| 超时 | 由 `timeout_seconds` 控制，默认 60 秒。 |
| Prompt | 见 `qwen_vision.go` 中的 `systemPrompt` 常量。 |

### 8. 异常处理与前端行为

| 场景 | 行为 |
|------|------|
| 无 API Key 且 Mock 开启 | 返回 `mock: true`，不调用外部 API。 |
| 无 API Key 且 Mock 关闭 | 返回 HTTP 500，并提示配置错误。 |
| API 调用或 JSON 解析失败 | 设置 `ocr_status=failed`，并返回 HTTP 500。 |
| 作业未发布或学生不属于该班级 | 返回 HTTP 400 / 403。 |

前端页面：

- 学生图片提交：`/student/homeworks/:id/upload`
- 教师复核：`/teacher/submissions/:id/review`

如果识别失败，学生可以切换到在线答题。

### 9. 验收状态与 V2 候选

| 验收项 | 状态 |
|--------|------|
| 上传 → 千问 / Mock → 可编辑答案表格 → 提交 → 规则批改 → 复核 / 发布 / 订正 | 已完成 |
| 低置信进入 `need_review` | 已完成；前端状态展示和后端 `0.80` 阈值均已实现。 |
| 识图 Token 用量和耗时写入 `ai_grading_logs` | 未实现。 |

V2 候选：

- 扩展 Prompt 和 `ocr_result_json` 结构。
- 将识图请求 / 响应指标写入 `ai_grading_logs`。
- 增加明确的 `processing` 状态。
- 支持教师端代传和多图提交。
- 整体置信度过低时禁止提交。
- 为简答题增加第二次 LLM 建议，但仍与最终给分权分离。

### 10. 结论

MVP 已闭环：

```text
千问 VL 或 Mock 识图
→ 学生确认
→ 规则批改
→ 教师复核
```

本文档中的接口名和字段应以已实现后端为准。产品层定位仍以 [`PRD.md`](../PRD.md) 为准。
