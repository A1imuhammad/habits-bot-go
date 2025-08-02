package handlers

import (
	"fmt"
	"habits/internal/models"
	"habits/internal/scheduler"
	"habits/internal/telegram/keyboards"
	"habits/postgress"
	"log"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

var userStates = make(map[int64]models.UserState)

func handlerStart(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	userID := update.Message.Chat.ID
	err := postgress.EnsureUserExists(userID)
	if err != nil {
		bot.Send(tgbotapi.NewMessage(userID, "❌ Ошибка при создании пользователя"))
		return
	}

	isFirstStart, err := postgress.IsFirstStart(userID)
	if err != nil {
		bot.Send(tgbotapi.NewMessage(userID, "❌ Ошибка при проверке статуса пользователя"))
		return
	}

	if !isFirstStart {
		timezone, err := postgress.UserTimezone(userID)
		if err == nil && timezone != "" {
			displayTimezone := strings.Replace(strings.Replace(timezone, "Etc/GMT+", "", 1), "Etc/GMT-", "+", 1)
			msg := tgbotapi.NewMessage(userID, fmt.Sprintf(`👋 Привет! Рад тебя видеть!
Я — твой помощник на пути к лучшей версии себя 💪

С моей помощью ты сможешь:
✅ Формировать полезные привычки (читать, заниматься спортом и т.д.)
✅ Отслеживать прогресс каждый день
✅ Получать напоминания, чтобы не забывать о важном
✅ Видеть наглядную статистику своих успехов
✅ Получать интересные факты о том, как работают привычки

Начни с малого — выбери свою первую привычку, а дальше я помогу тебе держать курс.
Ваш часовой пояс: UTC%s. Изменить его можно командой /settimezone.
Готов(а) прокачать себя? Тогда поехали! 🚀`, displayTimezone))
			msg.ReplyMarkup = keyboards.StartKeyboard
			bot.Send(msg)
			return
		}
	}

	userStates[userID] = models.UserState{State: "waiting_for_timezone"}
	msg := tgbotapi.NewMessage(userID, `👋 Привет! Рад тебя видеть!
Я — твой помощник на пути к лучшей версии себя 💪

С моей помощью ты сможешь:
✅ Формировать полезные привычки (читать, заниматься спортом и т.д.)
✅ Отслеживать прогресс каждый день
✅ Получать напоминания, чтобы не забывать о важном
✅ Видеть наглядную статистику своих успехов
✅ Получать интересные факты о том, как работают привычки

Чтобы начать, укажи свой часовой пояс. Это нужно для правильной отправки напоминаний.
Готов(а) прокачать себя? Тогда поехали! 🚀`)
	msg.ReplyMarkup = keyboards.WelcomeKeyboard
	bot.Send(msg)
}

func handlerCreateHabit(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	var chatID int64
	if update.CallbackQuery != nil && update.CallbackQuery.Data == "create_habit" {
		chatID = update.CallbackQuery.Message.Chat.ID
		userStates[chatID] = models.UserState{
			State: "waiting_for_habit_name",
		}
		msg := tgbotapi.NewMessage(chatID, "Напишите название привычки (о чём вам напоминать)")
		bot.Send(msg)
		return
	} else if update.Message != nil && update.Message.Text == "/create_habit" {
		chatID = update.Message.Chat.ID
		userStates[chatID] = models.UserState{
			State: "waiting_for_habit_name",
		}
		msg := tgbotapi.NewMessage(chatID, "Напишите название привычки (о чём вам напоминать)")
		bot.Send(msg)
		return
	}

	if update.Message != nil {
		chatID = update.Message.Chat.ID
		stateInfo, exists := userStates[chatID]
		if !exists {
			return
		}
		log.Printf("Checking state for user %d: %s", chatID, stateInfo.State)

		if stateInfo.State == "waiting_for_habit_name" {
			habitName := update.Message.Text
			err := postgress.EnsureUserExists(chatID)
			if err != nil {
				bot.Send(tgbotapi.NewMessage(chatID, "❌ Ошибка при создании пользователя"))
				return
			}
			habitID, err := postgress.CreateHabit(chatID, habitName, time.Time{})
			if err != nil {
				msg := tgbotapi.NewMessage(chatID, "❌ Ошибка при сохранении привычки")
				bot.Send(msg)
				return
			}

			userStates[chatID] = models.UserState{
				State:     "waiting_for_habit_time",
				HabitID:   habitID,
				HabitName: habitName,
			}

			msg := tgbotapi.NewMessage(chatID, "Выберите время, когда вы хотите получать напоминание о привычке (в формате ЧЧ:ММ, например, 14:30)")
			bot.Send(msg)
			return
		}

		if stateInfo.State == "waiting_for_habit_time" {
			habitTime := update.Message.Text
			parts := strings.Split(habitTime, ":")
			if len(parts) != 2 {
				msg := tgbotapi.NewMessage(chatID, "❌ Пожалуйста, введите время в формате ЧЧ:ММ (например, 14:30)")
				bot.Send(msg)
				return
			}
			hours, err := strconv.Atoi(parts[0])
			if err != nil || hours < 0 || hours > 23 {
				msg := tgbotapi.NewMessage(chatID, "❌ Часы должны быть от 0 до 23 (например, 14:30)")
				bot.Send(msg)
				return
			}
			minutes, err := strconv.Atoi(parts[1])
			if err != nil || minutes < 0 || minutes > 59 {
				msg := tgbotapi.NewMessage(chatID, "❌ Минуты должны быть от 0 до 59 (например, 14:30)")
				bot.Send(msg)
				return
			}

			timezone, err := postgress.UserTimezone(chatID)
			if err != nil {
				msg := tgbotapi.NewMessage(chatID, "❌ Пожалуйста, установите часовой пояс с помощью /settimezone")
				bot.Send(msg)
				return
			}

			loc, err := time.LoadLocation(timezone)
			if err != nil {
				log.Printf("Ошибка загрузки часового пояса %s: %v", timezone, err)
				bot.Send(tgbotapi.NewMessage(chatID, "❌ Ошибка часового пояса. Пожалуйста, установите его заново с помощью /settimezone"))
				return
			}

			localTimeStr := fmt.Sprintf("2000-01-01 %s:00", habitTime)
			localTime, err := time.ParseInLocation("2006-01-02 15:04:05", localTimeStr, loc)
			if err != nil {
				bot.Send(tgbotapi.NewMessage(chatID, "❌ Ошибка обработки времени"))
				return
			}

			reminderTime := localTime.UTC()

			err = postgress.UpdateHabitTime(stateInfo.HabitID, reminderTime)
			if err != nil {
				msg := tgbotapi.NewMessage(chatID, "❌ Ошибка при сохранении времени")
				bot.Send(msg)
				return
			}

			scheduler.RefreshReminderScheduler(bot)

			msg := tgbotapi.NewMessage(chatID, fmt.Sprintf(
				`✅ Отлично, привычка "%s" создана.Я буду напоминать о ней каждый день в %s.
Вам нужно будет отмечать, выполнена привычка или нет, для ведения статистики.`, stateInfo.HabitName, habitTime))
			msg.ReplyMarkup = keyboards.HabitAddedKeyboard
			bot.Send(msg)
			delete(userStates, chatID)
			return
		}
	}
}

func handlerSetTimezone(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	userStates[update.Message.Chat.ID] = models.UserState{
		State: "waiting_for_timezone",
	}
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Выберите ваш часовой пояс")
	msg.ReplyMarkup = keyboards.TimezoneMainKeyboard
	bot.Send(msg)
}

func handlerTimezoneInput(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	chatID := update.CallbackQuery.Message.Chat.ID
	callbackData := update.CallbackQuery.Data

	stateInfo, exists := userStates[chatID]
	if !exists || stateInfo.State != "waiting_for_timezone" {
		return
	}

	if callbackData == "tz_main" {
		msg := tgbotapi.NewEditMessageText(chatID, update.CallbackQuery.Message.MessageID, "Выберите ваш часовой пояс")
		msg.ReplyMarkup = &keyboards.TimezoneMainKeyboard
		bot.Send(msg)
		return
	}

	if callbackData == "tz_positive" {
		msg := tgbotapi.NewEditMessageText(chatID, update.CallbackQuery.Message.MessageID, "Выберите смещение UTC+")
		msg.ReplyMarkup = &keyboards.TimezonePositiveKeyboard
		bot.Send(msg)
		return
	}

	if callbackData == "tz_negative" {
		msg := tgbotapi.NewEditMessageText(chatID, update.CallbackQuery.Message.MessageID, "Выберите смещение UTC-")
		msg.ReplyMarkup = &keyboards.TimezoneNegativeKeyboard
		bot.Send(msg)
		return
	}

	if callbackData == "tz_fractional" {
		msg := tgbotapi.NewEditMessageText(chatID, update.CallbackQuery.Message.MessageID, "Выберите дробное смещение")
		msg.ReplyMarkup = &keyboards.TimezoneFractionalKeyboard
		bot.Send(msg)
		return
	}

	if strings.HasPrefix(callbackData, "tz_utc_") {
		timezone := strings.TrimPrefix(callbackData, "tz_utc_")
		if timezone == "UTC" {
			timezone = "UTC"
		} else {
			if strings.HasPrefix(timezone, "+") {
				timezone = "Etc/GMT" + strings.Replace(timezone, "+", "-", 1)
			} else if strings.HasPrefix(timezone, "-") {
				timezone = "Etc/GMT" + strings.Replace(timezone, "-", "+", 1)
			} else if strings.Contains(timezone, ":") {
				timezone = "Etc/GMT" + strings.Replace(strings.Replace(timezone, "+", "-", 1), "-", "+", 1)
			}
		}

		_, err := time.LoadLocation(timezone)
		if err != nil {
			msg := tgbotapi.NewEditMessageText(chatID, update.CallbackQuery.Message.MessageID, "❌ Неверный часовой пояс. Пожалуйста, выберите снова.")
			msg.ReplyMarkup = &keyboards.TimezoneMainKeyboard
			bot.Send(msg)
			return
		}

		err = postgress.SetUserTimezone(chatID, timezone)
		if err != nil {
			msg := tgbotapi.NewEditMessageText(chatID, update.CallbackQuery.Message.MessageID, "❌ Ошибка при сохранении часового пояса")
			bot.Send(msg)
			return
		}

		displayTimezone := strings.Replace(strings.Replace(timezone, "Etc/GMT+", "", 1), "Etc/GMT-", "+", 1)
		msg := tgbotapi.NewEditMessageText(chatID, update.CallbackQuery.Message.MessageID, fmt.Sprintf("✅ Часовой пояс успешно установлен: UTC%s", displayTimezone))
		msg.ReplyMarkup = &keyboards.StartKeyboard
		bot.Send(msg)
		delete(userStates, chatID)
	}
}

func handlerCheckHabitList(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	var chatID int64
	if update.CallbackQuery != nil {
		chatID = update.CallbackQuery.Message.Chat.ID
	} else if update.Message != nil {
		chatID = update.Message.Chat.ID
	} else {
		log.Println("Ошибка: ни CallbackQuery, ни Message не найдены")
		return
	}

	habits, err := postgress.HabitsList(chatID)
	if err != nil {
		msg := tgbotapi.NewMessage(chatID, "❌ Ошибка при получении привычек.")
		bot.Send(msg)
		return
	}

	if len(habits) == 0 {
		msg := tgbotapi.NewMessage(chatID, "У вас пока нет созданных привычек.")
		msg.ReplyMarkup = keyboards.HabitAddedKeyboard
		bot.Send(msg)
		return
	}

	timezone, err := postgress.UserTimezone(chatID)
	if err != nil {
		msg := tgbotapi.NewMessage(chatID, "❌ Пожалуйста, установите часовой пояс с помощью /settimezone")
		bot.Send(msg)
		return
	}
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		log.Printf("Ошибка загрузки часового пояса %s: %v", timezone, err)
		bot.Send(tgbotapi.NewMessage(chatID, "❌ Ошибка часового пояса"))
		return
	}

	text := "📋 Список привычек:\n\n"
	for i, h := range habits {
		text += fmt.Sprintf("💡 *%d.* %s\n⏰ Время: *%s*\n\n",
			i+1, h.Name, h.ReminderTime.In(loc).Format("15:04"))
	}
	text += "\n\n❗ Вы можете удалить или изменить созданную привычку. Выберите привычку для редактирования(отправьте номер)."
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "Markdown"
	msg.ReplyMarkup = keyboards.HabitAddedKeyboard
	bot.Send(msg)

	userStates[chatID] = models.UserState{
		State: "waiting_for_habit_number",
	}
}

func handlerHabitNumberInput(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	if update.Message != nil {
		stateInfo, exists := userStates[update.Message.Chat.ID]
		if !exists {
			return
		}

		if stateInfo.State == "waiting_for_habit_number" {
			habitNumber, err := strconv.Atoi(update.Message.Text)
			if err != nil {
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Пожалуйста, введите номер привычки.")
				bot.Send(msg)
				return
			}

			habits, err := postgress.HabitsList(update.Message.Chat.ID)
			if err != nil || habitNumber <= 0 || habitNumber > len(habits) {
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Пожалуйста, введите корректный номер привычки.")
				bot.Send(msg)
				return
			}

			selectedHabit := habits[habitNumber-1]
			userStates[update.Message.Chat.ID] = models.UserState{
				State:   "habit_selected",
				HabitID: selectedHabit.ID,
			}

			msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Вы выбрали: %s. Что вы хотите сделать?", selectedHabit.Name))
			msg.ReplyMarkup = keyboards.HabitActionKeyboard
			bot.Send(msg)
			return
		}
	}
}

func handlerHabitActionInput(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	stateInfo, exists := userStates[update.CallbackQuery.Message.Chat.ID]
	if !exists {
		return
	}

	if stateInfo.State == "habit_selected" {
		habitID := stateInfo.HabitID

		switch update.CallbackQuery.Data {
		case "delete_habit":
			err := postgress.DeleteHabit(habitID, bot)
			if err != nil {
				msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "❌ Ошибка при удалении привычки.")
				bot.Send(msg)
				return
			}

			scheduler.RefreshReminderScheduler(bot)
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "✅ Привычка успешно удалена.")
			msg.ReplyMarkup = keyboards.HabitAddedKeyboard
			bot.Send(msg)
			return
		case "edit_habit":
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Что вы хотите изменить? Название или время?")
			msg.ReplyMarkup = keyboards.HabitNameTimeKeyboard
			bot.Send(msg)

		}
	}
}

func handlerEditHabit(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	stateInfo, exists := userStates[update.CallbackQuery.Message.Chat.ID]
	if !exists {
		return
	}

	switch update.CallbackQuery.Data {
	case "edit_habit_name":
		userStates[update.CallbackQuery.Message.Chat.ID] = models.UserState{
			State:   "edit_habit_name_input",
			HabitID: stateInfo.HabitID,
		}
		msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Введите новое название привычки")
		bot.Send(msg)

	case "edit_habit_time":
		userStates[update.CallbackQuery.Message.Chat.ID] = models.UserState{
			State:   "edit_habit_time_input",
			HabitID: stateInfo.HabitID,
		}
		msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Введите новое время привычки (в формате ЧЧ:ММ, например, 14:30)")
		bot.Send(msg)
	}
}

func handlerEditHabitInput(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	stateInfo, exists := userStates[update.Message.Chat.ID]
	if !exists {
		return
	}

	habitID := stateInfo.HabitID

	switch stateInfo.State {
	case "edit_habit_name_input":
		newName := update.Message.Text
		err := postgress.UpdateHabitName(habitID, newName)
		if err != nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "❌ Ошибка при обновлении названия привычки.")
			bot.Send(msg)
			return
		}
		scheduler.RefreshReminderScheduler(bot)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "✅ Название привычки успешно обновлено.")
		msg.ReplyMarkup = keyboards.HabitEditedNameKeyboard
		bot.Send(msg)

	case "edit_habit_time_input":
		newTime := update.Message.Text
		parts := strings.Split(newTime, ":")
		if len(parts) != 2 {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "❌ Пожалуйста, введите время в формате ЧЧ:ММ (например, 14:30)")
			bot.Send(msg)
			return
		}
		hours, err := strconv.Atoi(parts[0])
		if err != nil || hours < 0 || hours > 23 {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "❌ Часы должны быть от 0 до 23 (например, 14:30)")
			bot.Send(msg)
			return
		}
		minutes, err := strconv.Atoi(parts[1])
		if err != nil || minutes < 0 || minutes > 59 {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "❌ Минуты должны быть от 0 до 59 (например, 14:30)")
			bot.Send(msg)
			return
		}

		timezone, err := postgress.UserTimezone(update.Message.Chat.ID)
		if err != nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "❌ Пожалуйста, установите часовой пояс с помощью /settimezone")
			bot.Send(msg)
			return
		}

		loc, err := time.LoadLocation(timezone)
		if err != nil {
			log.Printf("Ошибка загрузки часового пояса %s: %v", timezone, err)
			bot.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "❌ Ошибка часового пояса"))
			return
		}

		localTimeStr := fmt.Sprintf("2000-01-01 %s:00", newTime)
		localTime, err := time.ParseInLocation("2006-01-02 15:04:05", localTimeStr, loc)
		if err != nil {
			bot.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "❌ Ошибка обработки времени"))
			return
		}

		reminderTime := localTime.UTC()

		err = postgress.UpdateHabitTime(habitID, reminderTime)
		if err != nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "❌ Ошибка при обновлении времени привычки.")
			bot.Send(msg)
			return
		}
		scheduler.RefreshReminderScheduler(bot)

		msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("✅ Время привычки успешно обновлено: %s", newTime))
		msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData("⏪ Назад", "my_habits")))
		bot.Send(msg)
		delete(userStates, update.Message.Chat.ID)
	}
}

func handlerHabitReminder(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	chatID := update.CallbackQuery.Message.Chat.ID
	messageID := update.CallbackQuery.Message.MessageID

	if strings.HasPrefix(update.CallbackQuery.Data, "habit_done_") {
		habitID, err := strconv.Atoi(strings.TrimPrefix(update.CallbackQuery.Data, "habit_done_"))
		if err != nil {
			bot.Send(tgbotapi.NewMessage(chatID, "❌ Ошибка: неверный ID привычки"))
			return
		}

		err = postgress.MarkHabitAsDone(habitID)
		if err != nil {
			if err.Error() == "привычка уже отмечена сегодня" {
				editMsg := tgbotapi.NewEditMessageText(chatID, messageID, "⚠️ Вы уже отметили эту привычку!")
				bot.Send(editMsg)
			} else {
				bot.Send(tgbotapi.NewMessage(chatID, "❌ Ошибка при отметке привычки"))
			}
			return
		}

		editMsg := tgbotapi.NewEditMessageText(chatID, messageID, "💪 Привычка отмечена как выполненная!")
		bot.Send(editMsg)

	} else if strings.HasPrefix(update.CallbackQuery.Data, "habit_skip_") {
		habitID, err := strconv.Atoi(strings.TrimPrefix(update.CallbackQuery.Data, "habit_skip_"))
		if err != nil {
			bot.Send(tgbotapi.NewMessage(chatID, "❌ Ошибка: неверный ID привычки"))
			return
		}

		err = postgress.MarkHabitAsSkipped(habitID)
		if err != nil {
			if err.Error() == "привычка уже отмечена сегодня" {
				editMsg := tgbotapi.NewEditMessageText(chatID, messageID, "⚠️ Вы уже отметили эту привычку!")
				bot.Send(editMsg)
			} else {
				bot.Send(tgbotapi.NewMessage(chatID, "❌ Ошибка при отметке привычки"))
			}
			return
		}

		editMsg := tgbotapi.NewEditMessageText(chatID, messageID, "😕 Привычка отмечена как пропущенная!")
		bot.Send(editMsg)
	}
}

func handlerStatistics(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	var chatID int64
	if update.CallbackQuery != nil {
		chatID = update.CallbackQuery.Message.Chat.ID
	} else if update.Message != nil {
		chatID = update.Message.Chat.ID
	} else {
		log.Println("Ошибка: ни CallbackQuery, ни Message не найдены")
		return
	}

	habits, err := postgress.HabitsList(chatID)
	if err != nil {
		bot.Send(tgbotapi.NewMessage(chatID, "❌ Ошибка при получении статистики."))
		return
	}

	if len(habits) == 0 {
		msg := tgbotapi.NewMessage(chatID, "📊 У вас пока нет привычек для отображения статистики.")
		msg.ReplyMarkup = keyboards.StartKeyboard
		bot.Send(msg)
		return
	}

	timezone, err := postgress.UserTimezone(chatID)
	if err != nil {
		bot.Send(tgbotapi.NewMessage(chatID, "❌ Пожалуйста, установите часовой пояс с помощью /settimezone"))
		return
	}
	_, err1 := time.LoadLocation(timezone)
	if err1 != nil {
		log.Printf("Ошибка загрузки часового пояса %s: %v", timezone, err1)
		bot.Send(tgbotapi.NewMessage(chatID, "❌ Ошибка часового пояса"))
		return
	}

	text := "📈 *Ваша статистика по привычкам:*\n\n"
	for i, habit := range habits {
		stats, err := postgress.HabitStats(habit.ID)
		if err != nil {
			log.Printf("Ошибка при получении статистики для привычки %d: %v", habit.ID, err)
			continue
		}
		text += fmt.Sprintf(
			"*%d. %s*\n"+
				"🏁 Выполнено: *%d дней*\n"+
				"⏭️ Пропущено: *%d дней*\n"+
				"🔥 Серия: *%d дней*\n\n",
			i+1,
			habit.Name,
			stats.CompletedDays,
			stats.SkippedDays,
			stats.Streak,
		)
	}

	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "Markdown"
	msg.ReplyMarkup = keyboards.ForStatsKeyboard
	bot.Send(msg)
}

func handlerFactAboutHabits(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	var chatID int64
	if update.CallbackQuery != nil {
		chatID = update.CallbackQuery.Message.Chat.ID
	} else if update.Message != nil {
		chatID = update.Message.Chat.ID
	} else {
		log.Println("Ошибка: ни CallbackQuery, ни Message не найдены")
		return
	}

	fact, err := postgress.RandomFact()
	if err != nil {
		log.Printf("Ошибка при получении факта: %v", err)
		bot.Send(tgbotapi.NewMessage(chatID, "❌ Ошибка при получении факта"))
		return
	}
	text := fmt.Sprintf("🧠 Интересный факт:\n%s", fact)
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ReplyMarkup = keyboards.ForFactKeyboard
	bot.Send(msg)
}
func setBotCommands(bot *tgbotapi.BotAPI) error {
	commands := []tgbotapi.BotCommand{
		{Command: "start", Description: "🔹 Начать работу с ботом"},
		{Command: "create_habit", Description: "🎯 Создать новую привычку"},
		{Command: "fact", Description: "🌟 Получить интересный факт"},
		{Command: "my_habits", Description: "📋 Посмотреть список привычек"},
		{Command: "settimezone", Description: "⏰ Указать часовой пояс"},
		{Command: "statistics", Description: "📈 Посмотреть статистику"},
	}

	config := tgbotapi.NewSetMyCommands(commands...)

	_, err := bot.Request(config)
	if err != nil {
		return fmt.Errorf("ошибка при установке команд: %v", err)
	}
	return nil
}
func handleUpdate(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	if update.CallbackQuery != nil {
		bot.Send(tgbotapi.NewCallback(update.CallbackQuery.ID, ""))
		switch update.CallbackQuery.Data {
		case "set_timezone":
			userStates[update.CallbackQuery.Message.Chat.ID] = models.UserState{
				State: "waiting_for_timezone",
			}
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Выберите ваш часовой пояс")
			msg.ReplyMarkup = keyboards.TimezoneMainKeyboard
			bot.Send(msg)
		case "create_habit":
			_, err := postgress.UserTimezone(update.CallbackQuery.Message.Chat.ID)
			if err != nil {
				msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "❌ Пожалуйста, установите часовой пояс с помощью кнопки 'Указать часовой пояс' или команды /settimezone")
				bot.Send(msg)
				return
			}
			handlerCreateHabit(bot, update)
		case "statistics":
			_, err := postgress.UserTimezone(update.CallbackQuery.Message.Chat.ID)
			if err != nil {
				msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "❌ Пожалуйста, установите часовой пояс с помощью кнопки 'Указать часовой пояс' или команды /settimezone")
				bot.Send(msg)
				return
			}
			handlerStatistics(bot, update)
		case "my_habits":
			_, err := postgress.UserTimezone(update.CallbackQuery.Message.Chat.ID)
			if err != nil {
				msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "❌ Пожалуйста, установите часовой пояс с помощью кнопки 'Указать часовой пояс' или команды /settimezone")
				bot.Send(msg)
				return
			}
			handlerCheckHabitList(bot, update)
		case "delete_habit", "edit_habit":
			handlerHabitActionInput(bot, update)
		case "edit_habit_name", "edit_habit_time":
			handlerEditHabit(bot, update)
		case "tz_positive", "tz_negative", "tz_fractional", "tz_main":
			handlerTimezoneInput(bot, update)
		case "fact":
			handlerFactAboutHabits(bot, update)

		default:
			if strings.HasPrefix(update.CallbackQuery.Data, "tz_utc_") {
				handlerTimezoneInput(bot, update)
			}
			if strings.HasPrefix(update.CallbackQuery.Data, "habit_done_") || strings.HasPrefix(update.CallbackQuery.Data, "habit_skip_") {
				handlerHabitReminder(bot, update)
			}

		}
		return
	}

	if update.Message != nil {

		switch update.Message.Text {
		case "/start":
			handlerStart(bot, update)
			return
		case "/settimezone":
			handlerSetTimezone(bot, update)
			return
		case "/create_habit":
			handlerCreateHabit(bot, update)
		case "/statistics":
			handlerStatistics(bot, update)
		case "/my_habits":
			handlerCheckHabitList(bot, update)
		case "/fact":
			handlerFactAboutHabits(bot, update)
		}

		stateInfo, exists := userStates[update.Message.Chat.ID]
		if !exists {
			return
		}
		switch stateInfo.State {
		case "waiting_for_habit_name", "waiting_for_habit_time":
			handlerCreateHabit(bot, update)
		case "waiting_for_habit_number":
			handlerHabitNumberInput(bot, update)
		case "edit_habit_name_input", "edit_habit_time_input":
			handlerEditHabitInput(bot, update)
		case "waiting_for_timezone":
			bot.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "Пожалуйста, выберите часовой пояс с помощью кнопок"))
			return
		}

	}
}

func ListenUpdates(bot *tgbotapi.BotAPI) {
	if err := setBotCommands(bot); err != nil {
		log.Printf("Ошибка установки команд: %v", err)
	}
	offset := lastUpdates(bot)

	updateConfig := tgbotapi.NewUpdate(offset)
	updateConfig.Timeout = 60

	updates := bot.GetUpdatesChan(updateConfig)
	for update := range updates {
		handleUpdate(bot, update)
	}
}

func lastUpdates(bot *tgbotapi.BotAPI) int {
	updates, err := bot.GetUpdates(tgbotapi.UpdateConfig{
		Offset:  0,
		Limit:   1000,
		Timeout: 0,
	})
	if err != nil {
		log.Printf("Error getting updates: %v", err)
		return 0
	}

	if len(updates) > 0 {
		return updates[len(updates)-1].UpdateID + 1
	}

	return 0
}
