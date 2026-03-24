package main

import (
	"flag"
	"log"
	"tg-npc-media-bot/bot"
	"tg-npc-media-bot/config"
)

func main() {
	configPath := flag.String("config", "config.yaml", "配置文件路径")
	flag.Parse()

	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	// 加载配置
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	log.Printf("✅ 配置加载成功")

	// 创建并启动机器人
	b, err := bot.New(cfg)
	if err != nil {
		log.Fatalf("启动机器人失败: %v", err)
	}

	b.Run()
}
