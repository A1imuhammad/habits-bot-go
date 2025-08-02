package models

import "time"

type Habit struct {
	ID           int
	UserID       int64
	Name         string
	ReminderTime time.Time
	Timezone     string
}

type HabitStats struct {
	ID                int
	HabitID           int
	CompletedDays     int
	SkippedDays       int
	Streak            int
	LastCompletedDate *time.Time
}

type UserState struct {
	State     string
	HabitID   int
	HabitName string
}
