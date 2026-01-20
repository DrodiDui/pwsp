package workspace

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"
)

type APIClient struct {
	BaseURL string
	Token   string
	Client  *http.Client
}

// NewAPIClient - создает новый API клиент
func NewAPIClient(baseURL, token string) *APIClient {
	return &APIClient{
		BaseURL: baseURL,
		Token:   token,
		Client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetWorkspaces - получает список пространств
func (c *APIClient) GetWorkspaces() ([]Workspace, error) {
	url := fmt.Sprintf("%s/aggregator/v1/workspaces", c.BaseURL)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("не удалось создать запрос: %w", err)
	}

	log.Printf("Token: %s", c.Token)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.Token))
	req.Header.Set("Content-Type", "application/json")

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

	var workspacesResp []Workspace
	if err := json.Unmarshal(body, &workspacesResp); err != nil {
		return nil, fmt.Errorf("не удалось распарсить ответ: %w", err)
	}

	return workspacesResp, nil
}

// GetFirstWorkspaceID - получает ID первого workspace
func (c *APIClient) GetFirstWorkspaceID() (string, error) {
	workspaces, err := c.GetWorkspaces()
	if err != nil {
		return "", err
	}

	if len(workspaces) == 0 {
		return "", fmt.Errorf("workspace не найден")
	}

	return strconv.FormatInt(workspaces[0].WorkspaceID, 10), nil
}
