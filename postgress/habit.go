package postgress

import (
	"habits/internal/models"

	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/jackc/pgx/v5"
)

func EnsureUserExists(userID int64) error {
	query := `INSERT INTO users (id, is_first_start) VALUES ($1, TRUE) ON CONFLICT (id) DO NOTHING`
	_, err := Pool.Exec(context.Background(), query, userID)
	return err
}

func SetUserTimezone(userID int64, timezone string) error {
	query := `UPDATE users SET timezone = $1, is_first_start = FALSE WHERE id = $2`
	_, err := Pool.Exec(context.Background(), query, timezone, userID)
	return err
}

func UserTimezone(userID int64) (string, error) {
	var timezone string
	query := `SELECT timezone FROM users WHERE id = $1`
	err := Pool.QueryRow(context.Background(), query, userID).Scan(&timezone)
	if err != nil {
		if err == pgx.ErrNoRows {
			return "", errors.New("часовой пояс не установлен")
		}
		return "", err
	}
	if timezone == "" {
		return "", errors.New("часовой пояс не установлен")
	}
	return timezone, nil
}

func IsFirstStart(userID int64) (bool, error) {
	var isFirstStart bool
	query := `SELECT is_first_start FROM users WHERE id = $1`
	err := Pool.QueryRow(context.Background(), query, userID).Scan(&isFirstStart)
	if err == pgx.ErrNoRows {
		return true, nil
	}
	return isFirstStart, err
}

func SetUserFirstStart(userID int64, isFirstStart bool) error {
	query := `UPDATE users SET is_first_start = $1 WHERE id = $2`
	_, err := Pool.Exec(context.Background(), query, isFirstStart, userID)
	return err
}

func CreateHabit(userID int64, name string, reminderTime time.Time) (int, error) {
	// reminderTime передаётся как локальное время пользователя, сохраняем только время
	reminderTimeOnly := time.Date(0, 1, 1, reminderTime.Hour(), reminderTime.Minute(), reminderTime.Second(), 0, time.UTC)
	var habitID int
	query := `INSERT INTO habits (user_id, name, reminder_time) VALUES ($1, $2, $3) RETURNING id`
	err := Pool.QueryRow(context.Background(), query, userID, name, reminderTimeOnly).Scan(&habitID)
	if err != nil {
		return 0, fmt.Errorf("ошибка при создании привычки: %w", err)
	}
	return habitID, nil
}

func UpdateHabitTime(habitID int, reminderTime time.Time) error {
	// reminderTime передаётся как локальное время пользователя, сохраняем только время
	reminderTimeOnly := time.Date(0, 1, 1, reminderTime.Hour(), reminderTime.Minute(), reminderTime.Second(), 0, time.UTC)
	query := `UPDATE habits SET reminder_time = $1 WHERE id = $2`
	_, err := Pool.Exec(context.Background(), query, reminderTimeOnly, habitID)
	return err
}

func UpdateHabitName(habitID int, name string) error {
	query := `UPDATE habits SET name = $1 WHERE id = $2`
	_, err := Pool.Exec(context.Background(), query, name, habitID)
	return err
}

func HabitsList(userID int64) ([]models.Habit, error) {
	rows, err := Pool.Query(context.Background(),
		`SELECT id, user_id, name, reminder_time FROM habits WHERE user_id = $1 ORDER BY id`, userID)
	if err != nil {
		log.Printf("Ошибка при запросе привычек: %v", err)
		return nil, fmt.Errorf("ошибка при запросе привычек: %w", err)
	}
	defer rows.Close()

	var habits []models.Habit
	for rows.Next() {
		var habit models.Habit
		var reminderTimeTime time.Time
		if err := rows.Scan(&habit.ID, &habit.UserID, &habit.Name, &reminderTimeTime); err != nil {
			log.Printf("Ошибка при чтении привычек: %v", err)
			return nil, fmt.Errorf("ошибка при чтении привычек: %w", err)
		}
		habit.ReminderTime = reminderTimeTime
		habits = append(habits, habit)
	}
	return habits, nil
}

func DeleteHabit(habitID int, bot *tgbotapi.BotAPI) error {
	query := `DELETE FROM habits WHERE id = $1`
	_, err := Pool.Exec(context.Background(), query, habitID)
	if err != nil {
		return err
	}
	// Обновляем планировщик после удаления привычки

	return nil
}

func HabitsByTime(currentTime time.Time) ([]models.Habit, error) {
	query := `
        SELECT h.id, h.user_id, h.name, h.reminder_time, u.timezone
        FROM habits h
        JOIN users u ON h.user_id = u.id
        WHERE u.timezone IS NOT NULL
    `
	rows, err := Pool.Query(context.Background(), query)
	if err != nil {
		return nil, fmt.Errorf("ошибка при запросе привычек: %w", err)
	}
	defer rows.Close()

	var habits []models.Habit
	for rows.Next() {
		var habit models.Habit
		var timezoneStr string
		var reminderTimeTime time.Time
		err := rows.Scan(&habit.ID, &habit.UserID, &habit.Name, &reminderTimeTime, &timezoneStr)
		if err != nil {
			return nil, fmt.Errorf("ошибка при чтении привычек: %w", err)
		}

		habit.Timezone = timezoneStr
		loc, err := time.LoadLocation(timezoneStr)
		if err != nil {
			log.Printf("Ошибка загрузки часового пояса %s для привычки ID=%d: %v", timezoneStr, habit.ID, err)
			continue
		}

		log.Printf("Исходное reminder_time для ID=%d: %s (из базы как UTC)", habit.ID, reminderTimeTime.Format("15:04:05"))

		nowInUserZone := time.Now().In(loc)
		reminderTimeLocal := time.Date(nowInUserZone.Year(), nowInUserZone.Month(), nowInUserZone.Day(),
			reminderTimeTime.Hour(), reminderTimeTime.Minute(), reminderTimeTime.Second(), 0, loc)
		log.Printf("reminderTimeLocal для ID=%d: %s (%s)", habit.ID, reminderTimeLocal.Format("15:04:05"), loc)

		
		
		reminderTimeUTC := reminderTimeLocal.UTC()
		log.Printf("reminderTimeUTC для ID=%d: %s", habit.ID, reminderTimeUTC.Format("15:04:05"))
		offset := loc.String() 
		hoursOffset := strings.TrimPrefix(offset, "Etc/GMT") 
		hour, _ := strconv.Atoi(hoursOffset)
		reminderTimeUTC = reminderTimeLocal.Add(time.Duration(-hour) * time.Hour).UTC()

		currentTimeDay := time.Date(nowInUserZone.Year(), nowInUserZone.Month(), nowInUserZone.Day(),
			currentTime.Hour(), currentTime.Minute(), currentTime.Second(), 0, time.UTC)

		if reminderTimeUTC.Equal(currentTimeDay) {
			log.Printf("Совпадение времени для привычки ID=%d: reminderTime=%s UTC, currentTime=%s UTC",
				habit.ID, reminderTimeUTC.Format("15:04:05"), currentTimeDay.Format("15:04:05"))
			habit.ReminderTime = reminderTimeUTC
			habits = append(habits, habit)
		} else {
			log.Printf("Нет совпадения для привычки ID=%d: reminderTime=%s UTC, currentTime=%s UTC",
				habit.ID, reminderTimeUTC.Format("15:04:05"), currentTimeDay.Format("15:04:05"))
		}
	}
	return habits, nil
}

func MarkHabitAsDone(habitID int) error {
	var lastCompletedDate *time.Time
	query := `SELECT last_completed_date FROM habit_stats WHERE habit_id = $1`
	err := Pool.QueryRow(context.Background(), query, habitID).Scan(&lastCompletedDate)
	if err != nil && err != pgx.ErrNoRows {
		log.Printf("Ошибка при получении даты последней отметки привычки: %v", err)
		return err
	}

	if lastCompletedDate != nil && lastCompletedDate.Format("2006-01-02") == time.Now().Format("2006-01-02") {
		return errors.New("привычка уже отмечена сегодня")
	}

	query = `
        UPDATE habit_stats
        SET completed_days = completed_days + 1,
            streak = CASE
                WHEN last_completed_date = CURRENT_DATE - INTERVAL '1 day' THEN streak + 1
                ELSE 1
            END,
            last_completed_date = CURRENT_DATE
        WHERE habit_id = $1
    `
	result, err := Pool.Exec(context.Background(), query, habitID)
	if err != nil {
		log.Printf("Ошибка при обновлении статистики привычки: %v", err)
		return err
	}

	if result.RowsAffected() == 0 {
		query = `
            INSERT INTO habit_stats (habit_id, completed_days, skipped_days, streak, last_completed_date)
            VALUES ($1, 1, 0, 1, CURRENT_DATE)
        `
		_, err = Pool.Exec(context.Background(), query, habitID)
		if err != nil {
			log.Printf("Ошибка при создании статистики привычки: %v", err)
			return err
		}
	}
	return nil
}

func MarkHabitAsSkipped(habitID int) error {
	var lastCompletedDate *time.Time
	query := `SELECT last_completed_date FROM habit_stats WHERE habit_id = $1`
	err := Pool.QueryRow(context.Background(), query, habitID).Scan(&lastCompletedDate)
	if err != nil && err != pgx.ErrNoRows {
		log.Printf("Ошибка при получении даты последней отметки привычки: %v", err)
		return err
	}

	if lastCompletedDate != nil && lastCompletedDate.Format("2006-01-02") == time.Now().Format("2006-01-02") {
		return errors.New("привычка уже отмечена сегодня")
	}

	query = `
        UPDATE habit_stats
        SET skipped_days = skipped_days + 1,
            streak = 0
        WHERE habit_id = $1
    `
	result, err := Pool.Exec(context.Background(), query, habitID)
	if err != nil {
		log.Printf("Ошибка при обновлении статистики привычки: %v", err)
		return err
	}

	if result.RowsAffected() == 0 {
		query = `
            INSERT INTO habit_stats (habit_id, completed_days, skipped_days, streak)
            VALUES ($1, 0, 1, 0)
        `
		_, err = Pool.Exec(context.Background(), query, habitID)
		if err != nil {
			log.Printf("Ошибка при создании статистики привычки: %v", err)
			return err
		}
	}
	return nil
}

func HabitStats(habitID int) (models.HabitStats, error) {
	var stats models.HabitStats
	query := `
        SELECT id, habit_id, COALESCE(completed_days, 0), COALESCE(skipped_days, 0), COALESCE(streak, 0), last_completed_date
        FROM habit_stats
        WHERE habit_id = $1
    `
	err := Pool.QueryRow(context.Background(), query, habitID).Scan(
		&stats.ID,
		&stats.HabitID,
		&stats.CompletedDays,
		&stats.SkippedDays,
		&stats.Streak,
		&stats.LastCompletedDate,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.HabitStats{HabitID: habitID, CompletedDays: 0, SkippedDays: 0, Streak: 0}, nil
		}
		return stats, fmt.Errorf("ошибка при получении статистики: %w", err)
	}
	return stats, nil
}

func UniqueReminderTimes() ([]time.Time, error) {
	rows, err := Pool.Query(context.Background(), `
        SELECT DISTINCT EXTRACT(HOUR FROM reminder_time)::int AS hour,
                        EXTRACT(MINUTE FROM reminder_time)::int AS minute
        FROM habits
        WHERE reminder_time IS NOT NULL
    `)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var times []time.Time
	for rows.Next() {
		var hour, minute int
		if err := rows.Scan(&hour, &minute); err != nil {
			return nil, err
		}
		times = append(times, time.Date(0, 1, 1, hour, minute, 0, 0, time.UTC))
	}
	return times, nil
}


func RandomFact() (string, error) {
	query := `SELECT fact FROM habit_facts ORDER BY RANDOM() LIMIT 1`
	var fact string
	err := Pool.QueryRow(context.Background(), query).Scan(&fact)
	if err != nil {
		return "", fmt.Errorf("ошибка при получении случайного факта: %w", err)
	}
	return fact, nil
}