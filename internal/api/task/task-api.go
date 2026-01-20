package task

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type APIClient struct {
	BaseURL string
	Token   string
	Client  *http.Client
}

func NewAPIClient(baseURL, token string) *APIClient {
	return &APIClient{
		BaseURL: baseURL,
		Token:   token,
		Client: &http.Client{
			Timeout: 30 * time.Second,
			// Добавьте Transport для явного указания HTTP/1.1
			Transport: &http.Transport{
				ForceAttemptHTTP2: false,
				TLSNextProto:      make(map[string]func(authority string, c *tls.Conn) http.RoundTripper),
			},
		},
	}
}

func (c *APIClient) GetTasks(workspaceID string) ([]Task, error) {
	// Исправленная строка - убрали лишний workspaceID
	url := fmt.Sprintf("%s/aggregator/v1/tasks/assigned?offset=0&limit=100", c.BaseURL)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("не удалось создать запрос: %w", err)
	}

	// Явно указываем версию HTTP
	req.Proto = "HTTP/1.1"
	req.ProtoMajor = 1
	req.ProtoMinor = 1

	// Добавляем обязательные заголовки
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.Token))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Host", "ваш-хост") // Укажите правильный хост
	req.Header.Set("User-Agent", "GoClient/1.0")
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Connection", "close") // Закрывать соединение после запроса

	// Если нужно передать workspaceId в заголовке
	if workspaceID != "" {
		req.Header.Set("X-Workspace-Id", workspaceID)
	}

	// Для отладки можно дампить запрос
	// dump, _ := httputil.DumpRequestOut(req, true)
	// fmt.Printf("Request:\n%s\n", dump)

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ошибка при выполнении запроса: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ошибка API: статус %d, ответ: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать ответ: %w", err)
	}

	var tasksResp PageableTask
	if err := json.Unmarshal(body, &tasksResp); err != nil {
		return nil, fmt.Errorf("не удалось распарсить ответ: %w", err)
	}

	return tasksResp.Tasks, nil
}
