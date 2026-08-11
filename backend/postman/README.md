# Postman / Apifox 导入说明

## 文件

| 文件 | 说明 |
|------|------|
| `EduGraderAI.postman_collection.json` | 全部接口 |
| `EduGraderAI.postman_environment.json` | 本地环境变量 |

## Postman

1. 启动后端：`cd backend` → `go run ./cmd/server/`
2. **Import** → 选上述两个 JSON
3. 右上角环境选 **EduGraderAI Local**
4. 先跑 **00 Health** → **01 Auth → Login Student**（自动写入 `token`）
5. 按文件夹顺序测 **02 Student** → 换 **Login Teacher** → **03 Teacher**

## Apifox

导入 → Postman 格式 → 同样选择 Collection + 环境。

## 推荐闭环顺序

1. `Login Student` → `Submit Homework`（记下 `submissionId`）
2. `Login Teacher` → `List Submissions` → `Get Submission`
3. 把 `answerId` 改成 `need_review` 的题目 → `Review Answer`
4. `Publish Result to Student`
5. `Login Student` → `Get Submission Result` → `Submit Correction`

Demo：`teacher001` / `student001`，密码 `123456`。