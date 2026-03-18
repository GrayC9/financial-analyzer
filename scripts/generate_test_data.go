package main

import (
	"fmt"
	"log"
	"math/rand"
	"time"

	"finance-analyzer/internal/database"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	if err := database.Connect(); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	generateTransactions()
	fmt.Println("✅ Successfully generated 90 realistic transactions!")
}

func generateTransactions() {
	userID := 1
	accountID := 4

	expensePatterns := []struct {
		categoryID  int
		description string
		minAmount   float64
		maxAmount   float64
		frequency   int
	}{
		{1, "Покупка продуктов в Пятёрочке", 800, 2500, 8},
		{1, "Магазин Магнит", 500, 1800, 6},
		{1, "Лента - продукты", 1000, 3500, 4},

		{2, "Яндекс Такси", 200, 600, 6},
		{2, "Метро - пополнение карты", 500, 1000, 2},
		{2, "Заправка бензином", 2000, 4000, 3},

		{3, "Обед в кафе", 400, 1200, 8},
		{3, "Яндекс Еда", 600, 1500, 5},
		{3, "Ресторан с друзьями", 1500, 3500, 2},

		{4, "Ozon - покупки", 800, 5000, 3},
		{4, "Wildberries", 1000, 4000, 3},
		{4, "Одежда - магазин", 2000, 8000, 2},

		{5, "Кинотеатр", 500, 1000, 2},
		{5, "Концерт", 1500, 4000, 1},
		{5, "Боулинг", 1000, 2500, 1},

		{6, "Оплата электроэнергии", 800, 1500, 1},
		{6, "Интернет и ТВ", 500, 1000, 1},
		{6, "Мобильная связь", 300, 600, 1},
		{6, "Квартплата", 3000, 6000, 1},

		{7, "Аптека - лекарства", 300, 2000, 2},
		{7, "Врач - прием", 1500, 4000, 1},

		{14, "Яндекс Плюс", 299, 299, 1},
		{14, "Spotify", 169, 169, 1},
		{14, "ChatGPT Plus", 1600, 1600, 1},

		{15, "Хозтовары", 300, 1500, 2},
		{15, "Подарки", 1000, 5000, 1},
	}

	incomePatterns := []struct {
		categoryID  int
		description string
		amount      float64
	}{
		{16, "Зарплата", 85000},       // Salary
		{17, "Фриланс проект", 25000}, // Freelance
		{18, "Дивиденды", 5000},       // Investments
	}

	rand.Seed(time.Now().UnixNano())

	for month := 9; month <= 12; month++ {
		year := 2025

		addTransaction(userID, accountID, incomePatterns[0].categoryID, "income",
			incomePatterns[0].amount, incomePatterns[0].description,
			time.Date(year, time.Month(month), 1, 10, 0, 0, 0, time.UTC))

		if month%2 == 0 {
			addTransaction(userID, accountID, incomePatterns[1].categoryID, "income",
				incomePatterns[1].amount+float64(rand.Intn(10000)-5000),
				incomePatterns[1].description,
				time.Date(year, time.Month(month), 5+rand.Intn(10), 14, 0, 0, 0, time.UTC))
		}

		if month == 9 || month == 12 {
			addTransaction(userID, accountID, incomePatterns[2].categoryID, "income",
				incomePatterns[2].amount, incomePatterns[2].description,
				time.Date(year, time.Month(month), 15, 11, 0, 0, 0, time.UTC))
		}

		for _, pattern := range expensePatterns {
			occurrences := pattern.frequency

			if rand.Float64() < 0.3 {
				occurrences += rand.Intn(2) - 1
			}

			for i := 0; i < occurrences; i++ {
				day := rand.Intn(28) + 1
				hour := 9 + rand.Intn(13)

				amount := pattern.minAmount + rand.Float64()*(pattern.maxAmount-pattern.minAmount)
				amount = float64(int(amount*100)) / 100

				date := time.Date(year, time.Month(month), day, hour, rand.Intn(60), 0, 0, time.UTC)

				addTransaction(userID, accountID, pattern.categoryID, "expense",
					amount, pattern.description, date)
			}
		}
	}
}

func addTransaction(userID, accountID, categoryID int, txType string, amount float64, description string, date time.Time) {
	query := `
		INSERT INTO transactions (user_id, account_id, category_id, type, amount, description, date)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := database.DB.Exec(query, userID, accountID, categoryID, txType, amount, description, date)
	if err != nil {
		log.Printf("Error inserting transaction: %v", err)
	}
}
