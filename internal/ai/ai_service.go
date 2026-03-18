package ai

import (
	"bytes"
	"encoding/json"
	"finance-analyzer/internal/database"
	"finance-analyzer/internal/models"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type AIService struct {
	apiKey     string
	httpClient *http.Client
}

func NewAIService() *AIService {
	return &AIService{
		apiKey: os.Getenv("ANTHROPIC_API_KEY"),
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type ClaudeRequest struct {
	Model     string          `json:"model"`
	MaxTokens int             `json:"max_tokens"`
	Messages  []ClaudeMessage `json:"messages"`
}

type ClaudeMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ClaudeResponse struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Role    string `json:"role"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Model      string `json:"model"`
	StopReason string `json:"stop_reason"`
	Usage      struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

func (s *AIService) Chat(userID int, userMessage string) (string, error) {
	context, err := s.getFinancialContext(userID)
	if err != nil {
		return "", err
	}

	systemPrompt := fmt.Sprintf(`You are a helpful personal finance assistant. You analyze the user's spending patterns and provide insights.

Current Financial Context:
%s

Provide clear, actionable advice. Use specific numbers from their data. Be encouraging but honest about spending issues.`, context)

	history, err := s.getChatHistory(userID, 10)
	if err != nil {
		return "", err
	}

	messages := []ClaudeMessage{
		{Role: "user", Content: systemPrompt},
		{Role: "assistant", Content: "I understand. I'll analyze your financial data and provide helpful insights. What would you like to know?"},
	}

	for _, msg := range history {
		messages = append(messages, ClaudeMessage{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	messages = append(messages, ClaudeMessage{
		Role:    "user",
		Content: userMessage,
	})

	reqBody := ClaudeRequest{
		Model:     "claude-3-5-sonnet-20241022",
		MaxTokens: 1024,
		Messages:  messages,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("error marshaling request: %w", err)
	}

	req, err := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", s.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("error making request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("error reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errResp struct {
			Type  string `json:"type"`
			Error struct {
				Type    string `json:"type"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if jsonErr := json.Unmarshal(body, &errResp); jsonErr == nil && errResp.Error.Message != "" {
			if contains(errResp.Error.Message, "credit balance") {
				return "", fmt.Errorf("⚠️ Недостаточно кредитов на аккаунте Anthropic. Пожалуйста, пополните баланс на https://console.anthropic.com/")
			}
			if contains(errResp.Error.Message, "invalid API key") {
				return "", fmt.Errorf("❌ Неверный API ключ Anthropic. Проверьте ANTHROPIC_API_KEY в файле .env")
			}
			return "", fmt.Errorf("Ошибка AI: %s", errResp.Error.Message)
		}
		return "", fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var claudeResp ClaudeResponse
	if err := json.Unmarshal(body, &claudeResp); err != nil {
		return "", fmt.Errorf("error unmarshaling response: %w", err)
	}

	if len(claudeResp.Content) == 0 {
		return "", fmt.Errorf("empty response from Claude")
	}

	assistantMessage := claudeResp.Content[0].Text

	s.saveChatMessage(userID, "user", userMessage)
	s.saveChatMessage(userID, "assistant", assistantMessage)

	return assistantMessage, nil
}

func (s *AIService) getFinancialContext(userID int) (string, error) {
	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	endOfMonth := startOfMonth.AddDate(0, 1, 0).Add(-time.Second)

	var income, expenses float64
	query := `
		SELECT
			COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END), 0) as income,
			COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END), 0) as expenses
		FROM transactions
		WHERE user_id = $1 AND date >= $2 AND date <= $3
	`
	err := database.DB.QueryRow(query, userID, startOfMonth, endOfMonth).Scan(&income, &expenses)
	if err != nil {
		return "", err
	}

	var balance float64
	balanceQuery := `SELECT COALESCE(SUM(balance), 0) FROM accounts WHERE user_id = $1 AND is_active = true`
	err = database.DB.QueryRow(balanceQuery, userID).Scan(&balance)
	if err != nil {
		return "", err
	}

	categoryQuery := `
		SELECT c.name, COALESCE(SUM(t.amount), 0) as total
		FROM categories c
		LEFT JOIN transactions t ON c.id = t.category_id AND t.user_id = $1
			AND t.type = 'expense' AND t.date >= $2 AND t.date <= $3
		WHERE (c.is_system = true OR c.user_id = $1) AND c.type = 'expense'
		GROUP BY c.name
		HAVING SUM(t.amount) > 0
		ORDER BY total DESC
		LIMIT 5
	`

	rows, err := database.DB.Query(categoryQuery, userID, startOfMonth, endOfMonth)
	if err != nil {
		return "", err
	}
	defer rows.Close()

	categories := ""
	for rows.Next() {
		var name string
		var total float64
		rows.Scan(&name, &total)
		categories += fmt.Sprintf("- %s: $%.2f\n", name, total)
	}

	context := fmt.Sprintf(`
Total Balance: $%.2f
This Month's Income: $%.2f
This Month's Expenses: $%.2f
Net Savings This Month: $%.2f

Top Spending Categories:
%s
`, balance, income, expenses, income-expenses, categories)

	return context, nil
}

func (s *AIService) getChatHistory(userID, limit int) ([]models.ChatMessage, error) {
	query := `
		SELECT id, user_id, role, content, created_at
		FROM chat_messages
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`

	rows, err := database.DB.Query(query, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []models.ChatMessage
	for rows.Next() {
		var msg models.ChatMessage
		err := rows.Scan(&msg.ID, &msg.UserID, &msg.Role, &msg.Content, &msg.CreatedAt)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, nil
}

func (s *AIService) saveChatMessage(userID int, role, content string) error {
	query := `INSERT INTO chat_messages (user_id, role, content) VALUES ($1, $2, $3)`
	_, err := database.DB.Exec(query, userID, role, content)
	return err
}

func (s *AIService) AnalyzeSpending(userID int) (*models.AIInsight, error) {
	context, err := s.getFinancialContext(userID)
	if err != nil {
		return nil, err
	}

	prompt := fmt.Sprintf(`Analyze this financial data and provide ONE key insight or recommendation:

%s

Format your response as:
TITLE: [Short title]
MESSAGE: [2-3 sentences with specific actionable advice]
SEVERITY: [info/warning/critical]`, context)

	response, err := s.callClaude(prompt)
	if err != nil {
		return nil, err
	}

	insight := &models.AIInsight{
		UserID:    userID,
		Type:      "recommendation",
		Title:     "Spending Analysis",
		Message:   response,
		Severity:  "info",
		IsRead:    false,
		CreatedAt: time.Now(),
	}

	query := `
		INSERT INTO ai_insights (user_id, type, title, message, severity, is_read)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`

	err = database.DB.QueryRow(
		query,
		insight.UserID, insight.Type, insight.Title, insight.Message,
		insight.Severity, insight.IsRead,
	).Scan(&insight.ID, &insight.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("error saving insight: %w", err)
	}

	return insight, nil
}

func (s *AIService) callClaude(prompt string) (string, error) {
	reqBody := ClaudeRequest{
		Model:     "claude-3-5-sonnet-20241022",
		MaxTokens: 512,
		Messages: []ClaudeMessage{
			{Role: "user", Content: prompt},
		},
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", s.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		var errResp struct {
			Type  string `json:"type"`
			Error struct {
				Type    string `json:"type"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if jsonErr := json.Unmarshal(body, &errResp); jsonErr == nil && errResp.Error.Message != "" {
			if contains(errResp.Error.Message, "credit balance") {
				return "", fmt.Errorf("⚠️ Недостаточно кредитов на аккаунте Anthropic. Пожалуйста, пополните баланс на https://console.anthropic.com/")
			}
			if contains(errResp.Error.Message, "invalid API key") {
				return "", fmt.Errorf("❌ Неверный API ключ Anthropic. Проверьте ANTHROPIC_API_KEY в файле .env")
			}
			return "", fmt.Errorf("Ошибка AI: %s", errResp.Error.Message)
		}
		return "", fmt.Errorf("API error: %s", string(body))
	}

	var claudeResp ClaudeResponse
	if err := json.Unmarshal(body, &claudeResp); err != nil {
		return "", err
	}

	if len(claudeResp.Content) == 0 {
		return "", fmt.Errorf("empty response")
	}

	return claudeResp.Content[0].Text, nil
}

func (s *AIService) GetInsights(userID int, limit int) ([]models.AIInsight, error) {
	query := `
		SELECT id, user_id, type, title, message, severity, is_read, created_at
		FROM ai_insights
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`

	rows, err := database.DB.Query(query, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var insights []models.AIInsight
	for rows.Next() {
		var insight models.AIInsight
		err := rows.Scan(
			&insight.ID, &insight.UserID, &insight.Type, &insight.Title,
			&insight.Message, &insight.Severity, &insight.IsRead, &insight.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		insights = append(insights, insight)
	}

	return insights, nil
}

func contains(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}
