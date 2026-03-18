# Finance Analyzer

Веб-приложение для управления личными финансами с AI-ассистентом на базе Claude от Anthropic.

Приложение позволяет вести учёт доходов и расходов, управлять бюджетом по методологии YNAB ("Дай каждому рублю работу"), анализировать траты и получать персонализированные рекомендации от искусственного интеллекта.

## Содержание

- [Технологии](#технологии)
- [Возможности](#возможности)
- [Скриншоты](#скриншоты)
- [Требования](#требования)
- [Запуск проекта](#запуск-проекта)
  - [Вариант 1: Docker Compose (рекомендуется)](#вариант-1-docker-compose-рекомендуется)
  - [Вариант 2: Ручная установка](#вариант-2-ручная-установка)
- [Переменные окружения](#переменные-окружения)
- [Структура проекта](#структура-проекта)
- [API](#api)
- [Лицензия](#лицензия)

## Технологии

**Бэкенд:** Go 1.24, Gorilla Mux, PostgreSQL 15, Anthropic Claude API

**Фронтенд:** HTML/CSS/JavaScript, Chart.js

**Инфраструктура:** Docker, Docker Compose

## Возможности

- Управление несколькими счетами (наличные, карты, вклады)
- Учёт транзакций с автоматической категоризацией (21 предустановленная категория)
- Бюджетирование по методологии YNAB с отслеживанием в реальном времени
- Интерактивный дашборд с графиками и аналитикой
- AI-ассистент: анализ трат, обнаружение аномалий, рекомендации по бюджету, прогнозы расходов
- Отслеживание финансовых целей

## Скриншоты

### Главный дашборд
<!-- Вставьте скриншот главного дашборда -->
![Главный дашборд](docs/screenshots/dashboard.png)

### Список транзакций
<!-- Вставьте скриншот страницы транзакций -->
![Список транзакций](docs/screenshots/transactions.png)

### Управление бюджетом
<!-- Вставьте скриншот страницы бюджета -->
![Управление бюджетом](docs/screenshots/budget.png)

### AI-ассистент
<!-- Вставьте скриншот AI-ассистента -->
![AI-ассистент](docs/screenshots/ai-assistant.png)

## Требования

- **Go** 1.21 или выше — [скачать](https://golang.org/dl/)
- **PostgreSQL** 13 или выше — [скачать](https://www.postgresql.org/download/)
- **Anthropic API Key** — [получить](https://console.anthropic.com/)
- **Docker** и **Docker Compose** (для запуска через контейнеры) — [скачать](https://docs.docker.com/get-docker/)

## Запуск проекта

### Вариант 1: Docker Compose (рекомендуется)

Самый простой способ — всё поднимается в контейнерах, включая базу данных.

1. **Клонируйте репозиторий:**

```bash
git clone <url-репозитория>
cd finance_analyze
```

2. **Создайте файл `.env`:**

```bash
cp .env.example .env
```

3. **Заполните `.env` своими значениями:**

```env
DATABASE_URL=postgres://postgres:password@localhost:5432/finance_app?sslmode=disable
PORT=8080
ANTHROPIC_API_KEY=ваш_ключ_anthropic_api
SESSION_SECRET=случайная_строка_минимум_32_символа
```

> `ANTHROPIC_API_KEY` — обязательный параметр для работы AI-ассистента. Получить ключ можно на [console.anthropic.com](https://console.anthropic.com/).

4. **Запустите проект:**

```bash
docker-compose up --build
```

Или в фоновом режиме:

```bash
docker-compose up -d --build
```

5. **Откройте приложение в браузере:**

```
http://localhost:8081
```

6. **Остановка:**

```bash
docker-compose down
```

Для полной очистки (удаление данных БД):

```bash
docker-compose down -v
```

---

### Вариант 2: Ручная установка

Подходит, если вы хотите запускать приложение без Docker.

1. **Клонируйте репозиторий:**

```bash
git clone <url-репозитория>
cd finance_analyze
```

2. **Создайте базу данных PostgreSQL:**

```bash
psql -U postgres
```

```sql
CREATE DATABASE finance_app;
\q
```

3. **Создайте файл `.env`:**

```bash
cp .env.example .env
```

Отредактируйте `.env`, указав данные подключения к вашей БД и API-ключ:

```env
DATABASE_URL=postgres://postgres:ваш_пароль@localhost:5432/finance_app?sslmode=disable
PORT=8080
ANTHROPIC_API_KEY=ваш_ключ_anthropic_api
SESSION_SECRET=случайная_строка_минимум_32_символа
```

4. **Установите зависимости:**

```bash
go mod download
```

5. **Запустите приложение:**

```bash
go run cmd/server/main.go
```

При первом запуске миграции базы данных применятся автоматически.

6. **Откройте приложение в браузере:**

| Страница | URL |
|----------|-----|
| Дашборд | http://localhost:8080 |
| Транзакции | http://localhost:8080/transactions |
| Бюджет | http://localhost:8080/budget |
| AI-ассистент | http://localhost:8080/ai |

---

### Генерация тестовых данных

Для наполнения базы тестовыми транзакциями, счетами и бюджетами:

```bash
go run scripts/generate_test_data.go
```

### Сборка бинарного файла

```bash
go build -o finance-analyzer cmd/server/main.go
./finance-analyzer
```

## Переменные окружения

| Переменная | Описание | Обязательная | Пример |
|------------|----------|:------------:|--------|
| `DATABASE_URL` | Строка подключения к PostgreSQL | Да | `postgres://postgres:password@localhost:5432/finance_app?sslmode=disable` |
| `PORT` | Порт сервера | Нет (по умолчанию `8080`) | `8080` |
| `ANTHROPIC_API_KEY` | API-ключ Claude от Anthropic | Да | `sk-ant-api03-...` |
| `SESSION_SECRET` | Секретный ключ для сессий | Да | Любая случайная строка (мин. 32 символа) |

## Структура проекта

```
finance_analyze/
├── cmd/server/
│   └── main.go                    # Точка входа
├── internal/
│   ├── ai/
│   │   └── ai_service.go          # Интеграция с Claude API
│   ├── database/
│   │   └── database.go            # Подключение к БД и миграции
│   ├── handlers/
│   │   └── handlers.go            # HTTP-обработчики
│   ├── models/
│   │   └── models.go              # Модели данных
│   └── services/
│       ├── account_service.go     # Логика счетов
│       ├── budget_service.go      # Логика бюджетов
│       ├── category_service.go    # Логика категорий
│       ├── dashboard_service.go   # Логика дашборда
│       └── transaction_service.go # Логика транзакций
├── migrations/                    # SQL-миграции
├── scripts/                       # Вспомогательные скрипты
├── web/
│   ├── static/                    # CSS, JS
│   └── templates/                 # HTML-шаблоны страниц
├── .env.example                   # Шаблон переменных окружения
├── docker-compose.yml             # Конфигурация Docker Compose
├── Dockerfile                     # Сборка Docker-образа
├── go.mod                         # Зависимости Go
└── README.md
```

## API

### Дашборд
- `GET /api/dashboard` — статистика дашборда
- `GET /api/dashboard/trend?months=6` — тренд расходов

### Транзакции
- `GET /api/transactions` — список транзакций
- `POST /api/transactions` — создать транзакцию
- `GET /api/transactions/{id}` — получить транзакцию
- `PUT /api/transactions/{id}` — обновить транзакцию
- `DELETE /api/transactions/{id}` — удалить транзакцию

### Счета
- `GET /api/accounts` — список счетов
- `POST /api/accounts` — создать счёт
- `PUT /api/accounts/{id}` — обновить счёт
- `DELETE /api/accounts/{id}` — удалить счёт

### Категории
- `GET /api/categories` — список категорий
- `GET /api/categories?type=expense` — категории по типу

### Бюджет
- `GET /api/budgets?month=2025-01` — бюджеты за месяц
- `POST /api/budgets` — создать/обновить бюджет
- `GET /api/budgets/to-be-budgeted?month=2025-01` — доступно для распределения

### AI-ассистент
- `POST /api/ai/chat` — чат с AI-ассистентом
- `GET /api/ai/insights` — получить инсайты
- `POST /api/ai/analyze` — сгенерировать новый инсайт

## Лицензия

Проект с открытым исходным кодом, доступен для личного использования.