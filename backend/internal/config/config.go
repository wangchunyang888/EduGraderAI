package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config 应用配置（YAML + 环境变量覆盖）
type Config struct {
	Server ServerConfig `yaml:"server"`
	MySQL  MySQLConfig  `yaml:"mysql"`
	JWT    JWTConfig    `yaml:"jwt"`
	Upload UploadConfig `yaml:"upload"`
	Qwen   QwenConfig   `yaml:"qwen"`
}

type ServerConfig struct {
	Addr string `yaml:"addr"`
}

// MySQLConfig 数据库连接。优先使用 dsn；为空则按 host/port/user 等拼接。
type MySQLConfig struct {
	DSN      string `yaml:"dsn"`
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Database string `yaml:"database"`
	Charset  string `yaml:"charset"`
	ParseTime bool  `yaml:"parse_time"`
	Loc      string `yaml:"loc"`
}

// ConnectionString 返回 GORM MySQL DSN
func (m MySQLConfig) ConnectionString() string {
	if m.DSN != "" {
		return m.DSN
	}
	host := m.Host
	if host == "" {
		host = "127.0.0.1"
	}
	port := m.Port
	if port == 0 {
		port = 3306
	}
	user := m.User
	if user == "" {
		user = "root"
	}
	db := m.Database
	if db == "" {
		db = "edugraderai"
	}
	charset := m.Charset
	if charset == "" {
		charset = "utf8mb4"
	}
	loc := m.Loc
	if loc == "" {
		loc = "Local"
	}
	parseTime := "False"
	if m.ParseTime {
		parseTime = "True"
	}
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=%s&loc=%s",
		user, m.Password, host, port, db, charset, parseTime, loc)
}

type JWTConfig struct {
	Secret string `yaml:"secret"`
}

type UploadConfig struct {
	Dir string `yaml:"dir"`
}

type QwenConfig struct {
	APIKey           string `yaml:"api_key"`
	BaseURL          string `yaml:"base_url"`
	Model            string `yaml:"model"`
	UseMockWhenNoKey bool   `yaml:"use_mock_when_no_key"`
	TimeoutSeconds   int    `yaml:"timeout_seconds"`
}

var global *Config

// Load 读取配置文件。路径优先级：CONFIG_PATH 环境变量 > ./config.yaml > ./config/config.yaml
func Load() (*Config, error) {
	path := os.Getenv("CONFIG_PATH")
	if path == "" {
		candidates := []string{"config.yaml", filepath.Join("config", "config.yaml")}
		for _, p := range candidates {
			if _, err := os.Stat(p); err == nil {
				path = p
				break
			}
		}
		if path == "" {
			path = "config.yaml"
		}
	}

	cfg := defaultConfig()
	if _, err := os.Stat(path); err == nil {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read config %s: %w", path, err)
		}
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("parse config %s: %w", path, err)
		}
	}

	applyEnvOverrides(cfg)
	global = cfg
	return cfg, nil
}

func defaultConfig() *Config {
	return &Config{
		Server: ServerConfig{Addr: ":8080"},
		MySQL: MySQLConfig{
			Host:      "127.0.0.1",
			Port:      3306,
			User:      "root",
			Password:  "",
			Database:  "edugraderai",
			Charset:   "utf8mb4",
			ParseTime: true,
			Loc:       "Local",
		},
		JWT:    JWTConfig{Secret: "change-me-in-local-env"},
		Upload: UploadConfig{Dir: "uploads"},
		Qwen: QwenConfig{
			BaseURL:          "https://dashscope.aliyuncs.com/compatible-mode/v1",
			Model:            "qwen-vl-plus",
			UseMockWhenNoKey: true,
			TimeoutSeconds:   60,
		},
	}
}

func applyEnvOverrides(cfg *Config) {
	if v := os.Getenv("SERVER_ADDR"); v != "" {
		cfg.Server.Addr = v
	}
	if v := os.Getenv("MYSQL_DSN"); v != "" {
		cfg.MySQL.DSN = v
	}
	if v := os.Getenv("MYSQL_HOST"); v != "" {
		cfg.MySQL.Host = v
	}
	if v := os.Getenv("MYSQL_PORT"); v != "" {
		var port int
		if _, err := fmt.Sscanf(v, "%d", &port); err == nil {
			cfg.MySQL.Port = port
		}
	}
	if v := os.Getenv("MYSQL_USER"); v != "" {
		cfg.MySQL.User = v
	}
	if v := os.Getenv("MYSQL_PASSWORD"); v != "" {
		cfg.MySQL.Password = v
	}
	if v := os.Getenv("MYSQL_DATABASE"); v != "" {
		cfg.MySQL.Database = v
	}
	if v := os.Getenv("JWT_SECRET"); v != "" {
		cfg.JWT.Secret = v
	}
	if v := os.Getenv("UPLOAD_DIR"); v != "" {
		cfg.Upload.Dir = v
	}
	if v := os.Getenv("QWEN_API_KEY"); v != "" {
		cfg.Qwen.APIKey = v
	}
	if v := os.Getenv("QWEN_BASE_URL"); v != "" {
		cfg.Qwen.BaseURL = v
	}
	if v := os.Getenv("QWEN_MODEL"); v != "" {
		cfg.Qwen.Model = v
	}
}

// Get 返回已加载配置（须先 Load）
func Get() *Config {
	if global == nil {
		c, _ := Load()
		return c
	}
	return global
}