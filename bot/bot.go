package bot

import (
	"fmt"
	"log"
	"strings"
	"tg-npc-media-bot/config"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// Bot Telegram 机器人
type Bot struct {
	api *tgbotapi.BotAPI
	cfg *config.Config
}

// New 创建新的机器人实例
func New(cfg *config.Config) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(cfg.Bot.BotKey)
	if err != nil {
		return nil, fmt.Errorf("创建 Bot 失败: %w", err)
	}

	api.Debug = cfg.Bot.Debug
	log.Printf("✅ Bot 已登录: @%s", api.Self.UserName)

	b := &Bot{api: api, cfg: cfg}
	b.registerCommands()
	return b, nil
}

// registerCommands 注册 Bot 命令菜单
func (b *Bot) registerCommands() {
	commands := []tgbotapi.BotCommand{
		{Command: "start", Description: "使用说明"},
		{Command: "image", Description: "回显图片 /image <file_id>"},
		{Command: "video", Description: "回显视频 /video <file_id>"},
		{Command: "audio", Description: "回显音频 /audio <file_id>"},
		{Command: "document", Description: "回显文件 /document <file_id>"},
	}
	cfg := tgbotapi.NewSetMyCommands(commands...)
	if _, err := b.api.Request(cfg); err != nil {
		log.Printf("❌ 注册命令失败: %v", err)
	}
}

// Run 启动机器人，开始监听消息
func (b *Bot) Run() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := b.api.GetUpdatesChan(u)

	log.Println("🤖 开始监听消息...")

	for update := range updates {
		if update.Message != nil {
			b.handleMessage(update.Message)
		} else if update.ChannelPost != nil {
			b.handleMessage(update.ChannelPost)
		}
	}
}

// handleMessage 处理收到的消息
func (b *Bot) handleMessage(msg *tgbotapi.Message) {
	if !b.cfg.Monitor.Enabled {
		return
	}

	// 检查聊天类型
	if !b.cfg.IsChatTypeAllowed(msg.Chat.Type) {
		return
	}

	// 检查聊天 ID 白名单
	if !b.cfg.IsChatAllowed(msg.Chat.ID) {
		return
	}

	// 检查用户 ID 白名单 (频道消息可能没有 From)
	if msg.From != nil && !b.cfg.IsUserAllowed(msg.From.ID) {
		return
	}

	// 处理指令
	if msg.IsCommand() {
		b.handleCommand(msg)
		return
	}

	// 提取资源信息
	info := b.extractMediaInfo(msg)
	if info == nil {
		return
	}

	// 日志输出
	log.Printf("📥 收到资源 | 类型: %s | Chat: %d | File ID: %s", info.FileType, msg.Chat.ID, info.FileID)

	// 自动回复
	if b.cfg.Reply.AutoReply {
		b.sendReply(msg, info)
	}
}

// MediaInfo 资源信息
type MediaInfo struct {
	FileID   string
	FileType string
	FileName string
	FileSize int
}

// extractMediaInfo 从消息中提取资源的 file_id 信息
func (b *Bot) extractMediaInfo(msg *tgbotapi.Message) *MediaInfo {
	switch {
	case msg.Photo != nil && len(msg.Photo) > 0:
		// 取最大尺寸的图片
		photo := msg.Photo[len(msg.Photo)-1]
		return &MediaInfo{
			FileID:   photo.FileID,
			FileType: "photo",
			FileName: "photo.jpg",
			FileSize: photo.FileSize,
		}

	case msg.Video != nil:
		return &MediaInfo{
			FileID:   msg.Video.FileID,
			FileType: "video",
			FileName: msg.Video.FileName,
			FileSize: msg.Video.FileSize,
		}

	case msg.Document != nil:
		return &MediaInfo{
			FileID:   msg.Document.FileID,
			FileType: "document",
			FileName: msg.Document.FileName,
			FileSize: msg.Document.FileSize,
		}

	case msg.Audio != nil:
		return &MediaInfo{
			FileID:   msg.Audio.FileID,
			FileType: "audio",
			FileName: msg.Audio.FileName,
			FileSize: msg.Audio.FileSize,
		}

	case msg.Voice != nil:
		return &MediaInfo{
			FileID:   msg.Voice.FileID,
			FileType: "voice",
			FileName: "voice.ogg",
			FileSize: msg.Voice.FileSize,
		}

	case msg.VideoNote != nil:
		return &MediaInfo{
			FileID:   msg.VideoNote.FileID,
			FileType: "video_note",
			FileName: "video_note.mp4",
			FileSize: msg.VideoNote.FileSize,
		}

	case msg.Sticker != nil:
		return &MediaInfo{
			FileID:   msg.Sticker.FileID,
			FileType: "sticker",
			FileName: msg.Sticker.SetName + ".webp",
			FileSize: msg.Sticker.FileSize,
		}

	case msg.Animation != nil:
		return &MediaInfo{
			FileID:   msg.Animation.FileID,
			FileType: "animation",
			FileName: msg.Animation.FileName,
			FileSize: msg.Animation.FileSize,
		}

	default:
		return nil
	}
}

// handleCommand 处理指令
func (b *Bot) handleCommand(msg *tgbotapi.Message) {
	switch msg.Command() {
	case "start":
		text := "👋 欢迎使用 Media Bot！\n\n" +
			"📤 *文件上传说明*\n" +
			"直接向本 Bot 发送图片、视频、音频或文件，Bot 会自动回复该文件的详细信息，包括：\n" +
			"• 文件类型\n• 文件名\n• 文件大小\n• Chat ID\n• User ID\n• File ID\n\n" +
			"🛠 *可用命令*\n" +
			"/image `<file_id>` — 回显图片\n" +
			"/video `<file_id>` — 回显视频\n" +
			"/audio `<file_id>` — 回显音频\n" +
			"/document `<file_id>` — 回显文件"
		m := tgbotapi.NewMessage(msg.Chat.ID, text)
		m.ReplyToMessageID = msg.MessageID
		m.ParseMode = tgbotapi.ModeMarkdown
		if _, err := b.api.Send(m); err != nil {
			log.Printf("❌ 发送消息失败: %v", err)
		}
	case "image", "video", "audio", "document":
		fileID := strings.TrimSpace(msg.CommandArguments())
		if fileID == "" {
			b.sendText(msg.Chat.ID, msg.MessageID, fmt.Sprintf("请提供 file_id，例如：/%s <file_id>", msg.Command()))
			return
		}
		var chattable tgbotapi.Chattable
		switch msg.Command() {
		case "image":
			m := tgbotapi.NewPhoto(msg.Chat.ID, tgbotapi.FileID(fileID))
			m.ReplyToMessageID = msg.MessageID
			chattable = m
		case "video":
			m := tgbotapi.NewVideo(msg.Chat.ID, tgbotapi.FileID(fileID))
			m.ReplyToMessageID = msg.MessageID
			chattable = m
		case "audio":
			m := tgbotapi.NewAudio(msg.Chat.ID, tgbotapi.FileID(fileID))
			m.ReplyToMessageID = msg.MessageID
			chattable = m
		case "document":
			m := tgbotapi.NewDocument(msg.Chat.ID, tgbotapi.FileID(fileID))
			m.ReplyToMessageID = msg.MessageID
			chattable = m
		}
		if _, err := b.api.Send(chattable); err != nil {
			log.Printf("❌ 发送文件失败: %v", err)
			b.sendText(msg.Chat.ID, msg.MessageID, "发送失败，请检查 file_id 是否正确")
		}
	}
}

// sendText 发送纯文本消息
func (b *Bot) sendText(chatID int64, replyToMsgID int, text string) {
	m := tgbotapi.NewMessage(chatID, text)
	m.ReplyToMessageID = replyToMsgID
	if _, err := b.api.Send(m); err != nil {
		log.Printf("❌ 发送消息失败: %v", err)
	}
}

func (b *Bot) sendReply(msg *tgbotapi.Message, info *MediaInfo) {
	text := b.formatReply(msg, info)

	reply := tgbotapi.NewMessage(msg.Chat.ID, text)
	reply.ReplyToMessageID = msg.MessageID
	reply.ParseMode = ""

	if _, err := b.api.Send(reply); err != nil {
		log.Printf("❌ 回复消息失败: %v", err)
	}
}

// formatReply 根据模板格式化回复内容
func (b *Bot) formatReply(msg *tgbotapi.Message, info *MediaInfo) string {
	tmpl := b.cfg.Reply.Template
	if tmpl == "" {
		return fmt.Sprintf("File ID: %s", info.FileID)
	}

	fileSizeStr := formatFileSize(info.FileSize)

	userID := ""
	username := ""
	if msg.From != nil {
		userID = fmt.Sprintf("%d", msg.From.ID)
		username = msg.From.UserName
	}

	r := strings.NewReplacer(
		"{file_id}", info.FileID,
		"{file_type}", info.FileType,
		"{file_name}", info.FileName,
		"{file_size}", fileSizeStr,
		"{chat_id}", fmt.Sprintf("%d", msg.Chat.ID),
		"{user_id}", userID,
		"{username}", username,
		"{message_id}", fmt.Sprintf("%d", msg.MessageID),
	)

	return r.Replace(tmpl)
}

// formatFileSize 格式化文件大小
func formatFileSize(size int) string {
	if size <= 0 {
		return "未知"
	}

	const (
		KB = 1024
		MB = 1024 * KB
		GB = 1024 * MB
	)

	switch {
	case size >= GB:
		return fmt.Sprintf("%.2f GB", float64(size)/float64(GB))
	case size >= MB:
		return fmt.Sprintf("%.2f MB", float64(size)/float64(MB))
	case size >= KB:
		return fmt.Sprintf("%.2f KB", float64(size)/float64(KB))
	default:
		return fmt.Sprintf("%d B", size)
	}
}
