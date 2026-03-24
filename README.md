# tg-npc-media-bot

一个 Telegram 机器人，用于自动获取消息中媒体文件的 `file_id`，并支持通过 `file_id` 回显文件。

## 功能

- 监控私聊、群组、频道中的媒体消息（图片、视频、音频、文件、语音、贴纸等）
- 自动回复文件详细信息（类型、文件名、大小、Chat ID、User ID、File ID）
- 支持通过命令 + `file_id` 回显文件
- 支持白名单（用户 ID / 聊天 ID）过滤

## 命令

| 命令 | 说明 |
|------|------|
| `/start` | 查看使用说明 |
| `/image <file_id>` | 回显图片 |
| `/video <file_id>` | 回显视频 |
| `/audio <file_id>` | 回显音频 |
| `/document <file_id>` | 回显文件 |


## 预览

**发送媒体文件，自动回复资源信息：**

![自动回复资源信息](images/iShot_2026-03-24_17.45.07.png)

**`/start` 使用说明：**

![start 命令](images/iShot_2026-03-24_17.43.49.png)

**`/image <file_id>` 回显图片：**

![image 命令回显](images/iShot_2026-03-24_17.44.32.png)


## 配置

复制并编辑 `config.yaml`：

```yaml
bot:
  bot_key: "YOUR_BOT_TOKEN"  # 从 @BotFather 获取
  debug: false

monitor:
  enabled: true
  allowed_chat_types:
    - "private"
    - "group"
    - "supergroup"
    - "channel"
  allowed_user_ids: []   # 为空则不限制用户
  allowed_chat_ids: []   # 为空则不限制聊天

reply:
  auto_reply: true
  template: |
    📎 资源信息:
    ├ 类型: {file_type}
    ├ 文件名: {file_name}
    ├ 大小: {file_size}
    ├ Chat ID: {chat_id}
    ├ User ID: {user_id}
    └ File ID:
    {file_id}
```

### 模板变量

| 变量 | 说明 |
|------|------|
| `{file_id}` | 文件 ID |
| `{file_type}` | 文件类型 |
| `{file_name}` | 文件名 |
| `{file_size}` | 文件大小 |
| `{chat_id}` | 聊天 ID |
| `{user_id}` | 用户 ID |
| `{username}` | 用户名 |

## 部署

### Docker（推荐）

```bash
# 构建镜像
docker build -t tg-npc-media-bot .

# 运行（挂载配置文件）
docker run -d --name tg-npc-media-bot \
  -v $(pwd)/config.yaml:/app/config.yaml \
  tg-npc-media-bot
```

### 直接运行

```bash
go build -o tg-npc-media-bot .
./tg-npc-media-bot
```

> 确保 `config.yaml` 与可执行文件在同一目录下。
