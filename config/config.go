package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config 应用配置
type Config struct {
	Bot     BotConfig     `yaml:"bot"`
	Monitor MonitorConfig `yaml:"monitor"`
	Reply   ReplyConfig   `yaml:"reply"`
	Log     LogConfig     `yaml:"log"`
}

// BotConfig 机器人配置
type BotConfig struct {
	BotKey string `yaml:"bot_key"`
	Debug  bool   `yaml:"debug"`
}

// MonitorConfig 监控配置
type MonitorConfig struct {
	Enabled          bool     `yaml:"enabled"`
	AllowedChatTypes []string `yaml:"allowed_chat_types"`
	AllowedUserIDs   []int64  `yaml:"allowed_user_ids"`
	AllowedChatIDs   []int64  `yaml:"allowed_chat_ids"`
}

// ReplyConfig 回复配置
type ReplyConfig struct {
	AutoReply bool   `yaml:"auto_reply"`
	Template  string `yaml:"template"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level    string `yaml:"level"`
	ToFile   bool   `yaml:"to_file"`
	FilePath string `yaml:"file_path"`
}

// Load 从文件加载配置
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("配置校验失败: %w", err)
	}

	return cfg, nil
}

// validate 校验配置
func (c *Config) validate() error {
	if c.Bot.BotKey == "" || c.Bot.BotKey == "YOUR_BOT_TOKEN_HERE" {
		return fmt.Errorf("请在 config.yaml 中配置有效的 bot_key")
	}
	return nil
}

// IsUserAllowed 检查用户是否在白名单内
func (c *Config) IsUserAllowed(userID int64) bool {
	if len(c.Monitor.AllowedUserIDs) == 0 {
		return true
	}
	for _, id := range c.Monitor.AllowedUserIDs {
		if id == userID {
			return true
		}
	}
	return false
}

// IsChatAllowed 检查聊天是否在白名单内
func (c *Config) IsChatAllowed(chatID int64) bool {
	if len(c.Monitor.AllowedChatIDs) == 0 {
		return true
	}
	for _, id := range c.Monitor.AllowedChatIDs {
		if id == chatID {
			return true
		}
	}
	return false
}

// IsChatTypeAllowed 检查聊天类型是否允许
func (c *Config) IsChatTypeAllowed(chatType string) bool {
	if len(c.Monitor.AllowedChatTypes) == 0 {
		return true
	}
	for _, t := range c.Monitor.AllowedChatTypes {
		if t == "all" || t == chatType {
			return true
		}
	}
	return false
}
