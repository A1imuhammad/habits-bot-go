package scheduler

import (
	"fmt"
	"habits/postgress"
	"log"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/robfig/cron/v3"
)

var c *cron.Cron

func StartReminderScheduler(bot *tgbotapi.BotAPI) {
	c = cron.New(cron.WithSeconds(), cron.WithLocation(time.UTC))
	RefreshReminderScheduler(bot)
	c.Start()
	log.Println("📅 Планировщик напоминаний запущен")
}

func RefreshReminderScheduler(bot *tgbotapi.BotAPI) {
	if c == nil {
		c = cron.New(cron.WithSeconds(), cron.WithLocation(time.UTC))
		c.Start()
	}

	// Очищаем все существующие задачи
	c.Stop()
	entries := c.Entries()
	for _, entry := range entries {
		c.Remove(entry.ID)
	}
	c.Start()

	times, err := postgress.UniqueReminderTimes()
	if err != nil {
		log.Printf("Ошибка при получении времён напоминаний: %v", err)
		return
	}
	log.Printf("Найдено уникальных времён напоминаний: %d", len(times))
	for _, t := range times {
		hour, min, _ := t.Clock()
		
		spec := fmt.Sprintf("0 %d %d * * *", min, hour)
		log.Printf("Добавлено задание cron для времени %02d:%02d UTC", hour, min)
		_, err := c.AddFunc(spec, func() {
			log.Printf("Запуск sendRemindersAtTime для времени %s UTC", time.Now().UTC().Format("15:04:05"))
			sendRemindersAtTime(bot, time.Now().UTC())
		})
		if err != nil {
			log.Printf("Ошибка добавления задачи cron для %02d:%02d UTC: %v", hour, min, err)
		}
	}
	log.Println("📅 Планировщик напоминаний обновлён")
}

func sendRemindersAtTime(bot *tgbotapi.BotAPI, currentTime time.Time) {
	log.Printf("Поиск привычек для времени %s UTC", currentTime.Format("15:04:05"))
	habits, err := postgress.HabitsByTime(currentTime)
	if err != nil {
		log.Printf("❌ Ошибка при получении привычек: %v", err)
		return
	}
	log.Printf("Найдено привычек для отправки: %d", len(habits))
	for _, h := range habits {
		loc, err := time.LoadLocation(h.Timezone)
		if err != nil {
			log.Printf("Ошибка загрузки часового пояса %s для UserID=%d: %v", h.Timezone, h.UserID, err)
			continue
		}
		reminderTimeLocal := h.ReminderTime.In(loc).Format("15:04")

		log.Printf("Отправка напоминания для привычки ID=%d, UserID=%d, Name=%s, ReminderTime=%s (локальное)",
			h.ID, h.UserID, h.Name, reminderTimeLocal)
		msg := tgbotapi.NewMessage(h.UserID, fmt.Sprintf("Пора поработать над привычкой: *%s* в %s", h.Name, reminderTimeLocal))
		msg.ParseMode = "Markdown"
		buttons := tgbotapi.NewInlineKeyboardMarkup(
			tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData("✅ Выполнено", fmt.Sprintf("habit_done_%d", h.ID)),
				tgbotapi.NewInlineKeyboardButtonData("❌ Пропустить", fmt.Sprintf("habit_skip_%d", h.ID)),
			),
		)
		msg.ReplyMarkup = buttons
		_, err = bot.Send(msg)
		if err != nil {
			log.Printf("Ошибка отправки напоминания для привычки ID=%d: %v", h.ID, err)
		} else {
			log.Printf("Напоминание успешно отправлено для привычки ID=%d", h.ID)
		}
	}
}

func TestReminders(bot *tgbotapi.BotAPI) {
	log.Println("Тестирование отправки напоминаний")
	sendRemindersAtTime(bot, time.Now().UTC())
}