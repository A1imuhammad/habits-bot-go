# 🌱 Habits\_Bot

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat-square\&logo=go\&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-%23336791.svg?style=flat-square\&logo=postgresql\&logoColor=white)


Telegram-бот, который помогает формировать и отслеживать полезные привычки с напоминаниями, статистикой и интересными фактами.

---

## ✨ Описание

**Habits\_Bot** — это простой и удобный бот, помогающий пользователю создавать полезные привычки и отслеживать прогресс. Благодаря напоминаниям и статистике, пользователи могут лучше контролировать свои действия и выстраивать дисциплину.

Проект сделан с личным интересом к теме привычек и мотивации, с акцентом на пользу и практическое применение. Бот подходит абсолютно всем, кто хочет внедрить полезные изменения в свою жизнь.

---

## 🚀 Команды бота

* `/start` — 🔹 Начать работу с ботом
* `/create_habit` — 🎯 Создать новую привычку
* `/fact` — 🌟 Получить интересный факт
* `/my_habits` — 📋 Посмотреть список привычек
* `/settimezone` — ⏰ Указать часовой пояс
* `/statistics` — 📈 Посмотреть статистику

---

## 🧩 Основной функционал

* Создание привычек
* Напоминания (cron-планировщик)
* Учёт статистики: количество выполнений, пропусков, стрик
* Поддержка часового пояса пользователя
* Случайные мотивационные и образовательные факты о привычках

---

## 🛠️ Технологии

* **Язык:** Go
* **Библиотеки и инструменты:**

  * `go-telegram-bot-api`
  * `pgx`
  * `robfig/cron`
  * `cleanenv`
* **База данных:** PostgreSQL

---

## 📁 Структура проекта

```
HABITS_BOT/
├── cmd
│   └── main.go
├── internal
│   ├── models
│   │   └── models.go       
│   ├── scheduler
│   │   └── scheduler.go
│   └── telegram
│       ├── handlers.go
│       ├── keyboards.go
├── db
│       └──  schema.sql
├── config
│       ├── config.yaml
│       └── config.go
├── postgres
│       ├── postgres.go
│       └── habit.go
├── go.mod
├── go.sum
├── .env
└── README.md
```

---

## ⚙️ Установка и запуск

> Убедитесь, что у вас установлен Go (>= 1.21) и PostgreSQL.

### 1. Клонируйте репозиторий

```bash
git clone https://github.com/A1imuhammad/habits-bot-go.git
cd habits_bot
```

### 2. Настройте переменные окружения

Создайте файл `.env` в корне и добавьте в него:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=your_db_user
DB_PASSWORD=your_db_password
DB_NAME=habits_db

BOT_TOKEN=your_telegram_bot_token
```

### 3. Настройте `config.yaml`

Пример `config/config.yaml`:

```yaml
POSTGRES:
  POSTGRES_USER: your_db_user
  POSTGRES_PASSWORD: your_db_password
  POSTGRES_PORT: 5432
  POSTGRES_DB: habits_db
  POSTGRES_HOST: localhost


TELEGRAM:
  BOT_TOKEN: your_telegram_bot_token
```

### 4. Инициализируйте базу данных

Создайте базу данных и примените скрипт:

```bash
psql -U user -d habits_db -f db/schema.sql
```

### 5. Запустите бота

```bash
go run cmd/main.go
```

---

## 📦 Установка зависимостей

```bash
go mod tidy
```

---

## 🧑‍💻 Автор


Telegram: [@zag1rov](https://t.me/zag1rov)


