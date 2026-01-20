package configs

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type GlobalConfig struct {
	DeviceToken string `json:"device_token"`
}

type WorkspaceConfig struct {
	WorkspaceID string `json:"workspace_id,omitempty"`
}

type ConfigManager struct {
	GlobalConfigPath    string
	WorkspaceConfigPath string
}

func NewConfigManager() *ConfigManager {
	return &ConfigManager{}
}

// GetGlobalConfigPath возвращает путь к глобальному конфигу
func (cm *ConfigManager) GetGlobalConfigPath() (string, error) {
	if cm.GlobalConfigPath != "" {
		return cm.GlobalConfigPath, nil
	}

	homeDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("не удалось получить директорию конфигурации: %w", err)
	}

	configDir := filepath.Join(homeDir, "pwsp")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return "", fmt.Errorf("не удалось создать директорию конфигурации: %w", err)
	}

	configPath := filepath.Join(configDir, "config.json")
	cm.GlobalConfigPath = configPath
	return configPath, nil
}

// LoadGlobalConfig загружает глобальный конфиг
func (cm *ConfigManager) LoadGlobalConfig() (*GlobalConfig, error) {
	configPath, err := cm.GetGlobalConfigPath()
	if err != nil {
		return nil, err
	}

	config := &GlobalConfig{}

	// Если файл не существует, возвращаем пустой конфиг
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return config, nil
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать глобальный конфиг: %w", err)
	}

	if len(data) == 0 {
		return config, nil
	}

	if err := json.Unmarshal(data, config); err != nil {
		return nil, fmt.Errorf("не удалось распарсить глобальный конфиг: %w", err)
	}

	return config, nil
}

// SaveGlobalConfig сохраняет глобальный конфиг
func (cm *ConfigManager) SaveGlobalConfig(config *GlobalConfig) error {
	configPath, err := cm.GetGlobalConfigPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("не удалось сериализовать глобальный конфиг: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("не удалось сохранить глобальный конфиг: %w", err)
	}

	return nil
}

// LoadWorkspaceConfig загружает конфиг workspace
func (cm *ConfigManager) LoadWorkspaceConfig(configPath string) (*WorkspaceConfig, error) {
	config := &WorkspaceConfig{}

	// Если файл не существует, возвращаем пустой конфиг
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return config, nil
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать конфиг workspace: %w", err)
	}

	if len(data) == 0 {
		return config, nil
	}

	if err := json.Unmarshal(data, config); err != nil {
		return nil, fmt.Errorf("не удалось распарсить конфиг workspace: %w", err)
	}

	return config, nil
}

// SaveWorkspaceConfig сохраняет конфиг workspace
func (cm *ConfigManager) SaveWorkspaceConfig(configPath string, config *WorkspaceConfig) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("не удалось сериализовать конфиг workspace: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("не удалось сохранить конфиг workspace: %w", err)
	}

	return nil
}
