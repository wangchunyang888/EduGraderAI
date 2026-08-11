# Backend Configuration / 后端配置

[English](#english) | [中文](#中文)

---

## English

### Usage

1. Copy `config/config.example.yaml` to `config/config.yaml` for local development.
2. Do not commit `config/config.yaml` if it contains real local secrets.
3. Configuration lookup order:

```text
CONFIG_PATH → ./config.yaml → ./config/config.yaml
```

### MySQL

Recommended field-based configuration:

```yaml
mysql:
  host: "127.0.0.1"
  port: 3306
  user: "root"
  password: "your-local-password"
  database: "edugraderai"
  charset: "utf8mb4"
  parse_time: true
  loc: "Local"
```

Optional DSN configuration. If `dsn` is set, individual fields are ignored:

```yaml
mysql:
  dsn: "root:pass@tcp(127.0.0.1:3306)/edugraderai?charset=utf8mb4&parseTime=True&loc=Local"
```

### Environment Variables

| Variable | Description |
|----------|-------------|
| `CONFIG_PATH` | Custom configuration file path |
| `SERVER_ADDR` | Server listen address |
| `MYSQL_DSN` | Full MySQL DSN with highest priority |
| `MYSQL_HOST` / `MYSQL_PORT` / `MYSQL_USER` / `MYSQL_PASSWORD` / `MYSQL_DATABASE` | MySQL field overrides |
| `JWT_SECRET` | JWT signing secret |
| `UPLOAD_DIR` | Upload directory |
| `QWEN_API_KEY` / `QWEN_BASE_URL` / `QWEN_MODEL` | Qwen model configuration |

### Qwen-VL

When `qwen.api_key` is empty and `use_mock_when_no_key` is `true`, image recognition uses Mock mode for local demos.

`qwen.base_url` should end at `/v1`; do not include `/chat/completions`:

```yaml
qwen:
  base_url: "https://dashscope.aliyuncs.com/compatible-mode/v1"
```

Incorrect examples:

```yaml
base_url: "https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions"
base_url: "https://dashscope.aliyuncs.com/api-openai/v1/chat/completions"
```

Restart the backend after changing configuration.

---

## 中文

### 使用方式

1. 本地开发时，复制 `config/config.example.yaml` 为 `config/config.yaml`。
2. 如果 `config/config.yaml` 中包含真实本地密钥或密码，请不要提交到 Git。
3. 配置查找顺序：

```text
CONFIG_PATH → ./config.yaml → ./config/config.yaml
```

### MySQL

推荐使用分项配置：

```yaml
mysql:
  host: "127.0.0.1"
  port: 3306
  user: "root"
  password: "你的本地密码"
  database: "edugraderai"
  charset: "utf8mb4"
  parse_time: true
  loc: "Local"
```

也可以使用完整 DSN。设置 `dsn` 后会忽略上面的分项：

```yaml
mysql:
  dsn: "root:pass@tcp(127.0.0.1:3306)/edugraderai?charset=utf8mb4&parseTime=True&loc=Local"
```

### 环境变量覆盖

| 变量 | 说明 |
|------|------|
| `CONFIG_PATH` | 自定义配置文件路径 |
| `SERVER_ADDR` | 服务监听地址 |
| `MYSQL_DSN` | 完整 MySQL DSN，优先级最高 |
| `MYSQL_HOST` / `MYSQL_PORT` / `MYSQL_USER` / `MYSQL_PASSWORD` / `MYSQL_DATABASE` | MySQL 分项覆盖 |
| `JWT_SECRET` | JWT 签名密钥 |
| `UPLOAD_DIR` | 上传目录 |
| `QWEN_API_KEY` / `QWEN_BASE_URL` / `QWEN_MODEL` | 千问模型配置 |

### 千问 VL

当 `qwen.api_key` 为空且 `use_mock_when_no_key` 为 `true` 时，图片识别会使用 Mock 模式，方便本地演示。

`qwen.base_url` 只填写到 `/v1`，不要包含 `/chat/completions`：

```yaml
qwen:
  base_url: "https://dashscope.aliyuncs.com/compatible-mode/v1"
```

错误示例：

```yaml
base_url: "https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions"
base_url: "https://dashscope.aliyuncs.com/api-openai/v1/chat/completions"
```

修改配置后需要重启后端服务。
