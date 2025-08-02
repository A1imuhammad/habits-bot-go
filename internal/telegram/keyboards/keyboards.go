package keyboards

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

var WelcomeKeyboard = tgbotapi.NewInlineKeyboardMarkup(
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("🌟 Интересный факт", "fact"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("⏰ Указать часовой пояс", "set_timezone"),
	),
)

var StartKeyboard = tgbotapi.NewInlineKeyboardMarkup(
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("🎯 Создать привычку", "create_habit"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("🌟 Интересный факт", "fact"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("⏰ Указать часовой пояс", "set_timezone"),
	),
)

var ForStatsKeyboard = tgbotapi.NewInlineKeyboardMarkup(
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("🎯 Создать привычку", "create_habit"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("📋 Мои привычки", "my_habits"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("🌟 Интересный факт", "fact"),
	),
)

var ForFactKeyboard = tgbotapi.NewInlineKeyboardMarkup(
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("🌟 Ещё один факт", "fact"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("🎯 Создать привычку", "create_habit"),
	),
)

var HabitAddedKeyboard = tgbotapi.NewInlineKeyboardMarkup(
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("➕ Добавить ещё одну привычку", "create_habit"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("📈 Посмотреть статистику", "statistics"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("📋 Мои привычки", "my_habits"),
	),
)

var HabitActionKeyboard = tgbotapi.NewInlineKeyboardMarkup(
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("✏️ Изменить", "edit_habit"),
		tgbotapi.NewInlineKeyboardButtonData("🗑 Удалить", "delete_habit"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("⏪ Назад", "my_habits"),
	),
)

var HabitNameTimeKeyboard = tgbotapi.NewInlineKeyboardMarkup(
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("✏️ Изменить название", "edit_habit_name"),
		tgbotapi.NewInlineKeyboardButtonData("✏️ Изменить время", "edit_habit_time"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("⏪ Назад", "my_habits"),
	),
)

var HabitEditedNameKeyboard = tgbotapi.NewInlineKeyboardMarkup(
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("✏️ Изменить время", "edit_habit_time"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("⏪ Назад", "my_habits"),
	),
)

var TimezoneMainKeyboard = tgbotapi.NewInlineKeyboardMarkup(
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("UTC+ (положительные)", "tz_positive"),
		tgbotapi.NewInlineKeyboardButtonData("UTC- (отрицательные)", "tz_negative"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("Дробные (UTC±X:Y)", "tz_fractional"),
		tgbotapi.NewInlineKeyboardButtonData("UTC+0", "tz_utc_UTC"),
	),
)

var TimezonePositiveKeyboard = tgbotapi.NewInlineKeyboardMarkup(
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("UTC+1", "tz_utc_+1"),
		tgbotapi.NewInlineKeyboardButtonData("UTC+2", "tz_utc_+2"),
		tgbotapi.NewInlineKeyboardButtonData("UTC+3", "tz_utc_+3"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("UTC+4", "tz_utc_+4"),
		tgbotapi.NewInlineKeyboardButtonData("UTC+5", "tz_utc_+5"),
		tgbotapi.NewInlineKeyboardButtonData("UTC+6", "tz_utc_+6"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("UTC+7", "tz_utc_+7"),
		tgbotapi.NewInlineKeyboardButtonData("UTC+8", "tz_utc_+8"),
		tgbotapi.NewInlineKeyboardButtonData("UTC+9", "tz_utc_+9"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("UTC+10", "tz_utc_+10"),
		tgbotapi.NewInlineKeyboardButtonData("UTC+11", "tz_utc_+11"),
		tgbotapi.NewInlineKeyboardButtonData("UTC+12", "tz_utc_+12"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("UTC+13", "tz_utc_+13"),
		tgbotapi.NewInlineKeyboardButtonData("UTC+14", "tz_utc_+14"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("⏪ Назад", "tz_main"),
	),
)

var TimezoneNegativeKeyboard = tgbotapi.NewInlineKeyboardMarkup(
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("UTC-1", "tz_utc_-1"),
		tgbotapi.NewInlineKeyboardButtonData("UTC-2", "tz_utc_-2"),
		tgbotapi.NewInlineKeyboardButtonData("UTC-3", "tz_utc_-3"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("UTC-4", "tz_utc_-4"),
		tgbotapi.NewInlineKeyboardButtonData("UTC-5", "tz_utc_-5"),
		tgbotapi.NewInlineKeyboardButtonData("UTC-6", "tz_utc_-6"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("UTC-7", "tz_utc_-7"),
		tgbotapi.NewInlineKeyboardButtonData("UTC-8", "tz_utc_-8"),
		tgbotapi.NewInlineKeyboardButtonData("UTC-9", "tz_utc_-9"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("UTC-10", "tz_utc_-10"),
		tgbotapi.NewInlineKeyboardButtonData("UTC-11", "tz_utc_-11"),
		tgbotapi.NewInlineKeyboardButtonData("UTC-12", "tz_utc_-12"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("⏪ Назад", "tz_main"),
	),
)

var TimezoneFractionalKeyboard = tgbotapi.NewInlineKeyboardMarkup(
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("UTC+3:30", "tz_utc_+3:30"),
		tgbotapi.NewInlineKeyboardButtonData("UTC+4:30", "tz_utc_+4:30"),
		tgbotapi.NewInlineKeyboardButtonData("UTC+5:30", "tz_utc_+5:30"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("UTC+5:45", "tz_utc_+5:45"),
		tgbotapi.NewInlineKeyboardButtonData("UTC+6:30", "tz_utc_+6:30"),
		tgbotapi.NewInlineKeyboardButtonData("UTC+9:30", "tz_utc_+9:30"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("UTC+10:30", "tz_utc_+10:30"),
		tgbotapi.NewInlineKeyboardButtonData("UTC+12:45", "tz_utc_+12:45"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("UTC-3:30", "tz_utc_-3:30"),
		tgbotapi.NewInlineKeyboardButtonData("UTC-4:30", "tz_utc_-4:30"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("⏪ Назад", "tz_main"),
	),
)
