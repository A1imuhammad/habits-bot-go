package main

import (
	"habits/config"
	"habits/internal/telegram/handlers"
	"habits/postgress"
	"habits/internal/scheduler"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	cfg, err := config.New()
	if err != nil {
		log.Fatalf("Ошибка чтения конфига: %v", err)
	}
	err1 := postgress.InitDB(cfg.Postgres)
	if err1 != nil {
		log.Fatalf("Ошибка подключения к БД: %v", err1)
	}

	bot, err := tgbotapi.NewBotAPI(cfg.Telegram.Token)
	if err != nil {
		log.Fatalf("Ошибка создания бота: %v", err)
	}

	scheduler.TestReminders(bot)

	bot.Debug = true

	go scheduler.StartReminderScheduler(bot)
	handlers.ListenUpdates(bot)
}
