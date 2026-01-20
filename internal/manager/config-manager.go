package manager

import (
	"log"
	"os"
	"path/filepath"
)

const workspace_config_dir = ".pwsp"

func CheckWorkspaceConfig(root string) bool {
	pwspPath := filepath.Join(root, workspace_config_dir)

	if info, err := os.Stat(pwspPath); err == nil && info.IsDir() {
		return true
	}

	return false
}

// CreateWorkspaceConfig создает системный каталог и конфигурационный файл
func CreateWorkspaceConfig(root string) error {
	pwspPath := filepath.Join(root, workspace_config_dir)

	if err := os.MkdirAll(pwspPath, 0755); err != nil {
		log.Printf("Failed to create system directory: %v", err)
		return err
	}

	log.Printf("Created directory: %s", pwspPath)

	configFilePath := filepath.Join(pwspPath, "config.json")

	if _, err := os.Stat(configFilePath); os.IsNotExist(err) {
		// Создаем пустой JSON конфиг
		initialContent := []byte("{\n  \"workspace_id\": \"\"\n}")

		if err := os.WriteFile(configFilePath, initialContent, 0644); err != nil {
			log.Printf("Failed to create config file: %v", err)
			return err
		}

		log.Printf("Created config file: %s", configFilePath)
	} else {
		log.Printf("Config file already exists: %s", configFilePath)
	}

	return nil
}

func GetWorkspaceConfigPath(root string) string {
	return filepath.Join(root, workspace_config_dir, "config.json")
}

func GetWorkspaceDirPath(root string) string {
	return filepath.Join(root, workspace_config_dir)
}

func IsInitialized() (bool, string, error) {
	root, err := os.Getwd()
	if err != nil {
		return false, "", err
	}

	return CheckWorkspaceConfig(root), root, nil
}

func CheckWorkspaceConfigOrCreate(root string) {
	if !CheckWorkspaceConfig(root) {
		log.Printf("Workspace not initialized. Creating...")
		if err := CreateWorkspaceConfig(root); err != nil {
			log.Fatalf("Failed to create workspace config: %v", err)
		}
		log.Printf("Workspace initialized successfully")
	} else {
		log.Printf("Workspace already initialized")
	}
}
