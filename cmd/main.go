package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"os/exec"
	"pwsp/internal/api/workspace"
	"pwsp/internal/auth"
	"pwsp/internal/command"
	"pwsp/internal/configs"
	"pwsp/internal/manager"
	"runtime"
	"strconv"
	"strings"

	"github.com/eiannone/keyboard"
)

const defaultServerURL = "http://localhost:3000" // TODO: заменить на реальный URL
const clientUrl = "http://localhost:3000"

func getServerURL() string {
	serverURL := "http://192.168.0.101:10000"
	if serverURL == "" {
		return defaultServerURL
	}
	return serverURL
}

// clearScreen - очищает экран терминала
func clearScreen() {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "cls")
	default:
		cmd = exec.Command("clear")
	}
	cmd.Stdout = os.Stdout
	cmd.Run()
}

// resetStyle - сбрасывает стиль текста
func resetStyle() {
	fmt.Print("\033[0m")
}

// reverseStyle - инвертирует цвета (для выделения)
func reverseStyle() {
	fmt.Print("\033[7m")
}

// selectWorkspace - интерактивный выбор workspace из списка с навигацией стрелками
func selectWorkspace(apiClient *workspace.APIClient) (string, error) {
	// Получаем список всех workspace
	workspaces, err := apiClient.GetWorkspaces()
	if err != nil {
		return "", fmt.Errorf("ошибка получения списка workspace: %w", err)
	}

	if len(workspaces) == 0 {
		return "", fmt.Errorf("workspace не найдены")
	}

	// Если только один workspace, возвращаем его автоматически
	if len(workspaces) == 1 {
		workspaceID := strconv.FormatInt(workspaces[0].WorkspaceID, 10)
		fmt.Printf("\nНайден только один workspace: %s (ID: %s)\n", workspaces[0].WorkspaceName, workspaceID)
		return workspaceID, nil
	}

	// Инициализируем клавиатуру
	err = keyboard.Open()
	if err != nil {
		return "", fmt.Errorf("ошибка инициализации клавиатуры: %w", err)
	}
	defer keyboard.Close()

	selectedIndex := 0

	// Функция для отрисовки меню
	renderMenu := func() {
		clearScreen()
		fmt.Println(strings.Repeat("=", 70))
		fmt.Println("  Выберите workspace (↑/↓ - навигация, Пробел/Enter - выбор)")
		fmt.Println(strings.Repeat("=", 70))
		fmt.Println()

		for i, ws := range workspaces {
			status := "Неизвестно"
			if ws.WorkspaceStatus.ItemCode != "" {
				status = ws.WorkspaceStatus.ItemCode
			}

			// Выделяем выбранный элемент
			if i == selectedIndex {
				reverseStyle()
				fmt.Print("▶ ")
			} else {
				fmt.Print("  ")
			}

			fmt.Printf("%s (ID: %d)", ws.WorkspaceName, ws.WorkspaceID)
			resetStyle()

			if ws.Description != "" {
				fmt.Printf(" - %s", ws.Description)
			}
			fmt.Printf(" [%s]", status)
			fmt.Println()
		}
		fmt.Println()
		fmt.Println("Используйте стрелки ↑/↓ для навигации, Пробел или Enter для выбора")
	}

	// Первоначальная отрисовка
	renderMenu()

	// Читаем нажатия клавиш
	for {
		char, key, err := keyboard.GetKey()
		if err != nil {
			return "", fmt.Errorf("ошибка чтения клавиши: %w", err)
		}

		// Обработка клавиш
		switch {
		case key == keyboard.KeyArrowUp:
			if selectedIndex > 0 {
				selectedIndex--
				renderMenu()
			}
		case key == keyboard.KeyArrowDown:
			if selectedIndex < len(workspaces)-1 {
				selectedIndex++
				renderMenu()
			}
		case key == keyboard.KeyEnter || key == keyboard.KeySpace || char == ' ':
			// Выбор подтвержден
			clearScreen()
			selectedWorkspace := workspaces[selectedIndex]
			workspaceID := strconv.FormatInt(selectedWorkspace.WorkspaceID, 10)
			fmt.Printf("Выбран workspace: %s (ID: %s)\n", selectedWorkspace.WorkspaceName, workspaceID)
			return workspaceID, nil
		case key == keyboard.KeyEsc:
			// Выход без выбора
			clearScreen()
			return "", fmt.Errorf("выбор отменен")
		}
	}
}

func main() {
	// Инициализация менеджера конфигов
	configManager := configs.NewConfigManager()

	// Проверяем глобальный конфиг и device_token
	globalConfig, err := configManager.LoadGlobalConfig()
	if err != nil {
		log.Fatalf("Ошибка загрузки глобального конфига: %v", err)
	}

	// Если device_token отсутствует, запускаем процесс авторизации
	if globalConfig.DeviceToken == "" {
		log.Println("Device token не найден. Запуск процесса авторизации...")

		deviceToken, err := auth.InitializeDevice(clientUrl)
		if err != nil {
			log.Fatalf("Ошибка авторизации устройства: %v", err)
		}

		// Сохраняем device_token в глобальный конфиг
		globalConfig.DeviceToken = deviceToken
		if err := configManager.SaveGlobalConfig(globalConfig); err != nil {
			log.Fatalf("Ошибка сохранения глобального конфига: %v", err)
		}

		log.Println("Device token успешно сохранен в глобальный конфиг")
	} else {
		log.Println("Device token найден в глобальном конфиге")
	}

	// Получаем текущую директорию
	root, err := manager.RootDir()
	if err != nil {
		log.Fatalf("Ошибка чтения директории: %v", err)
	}

	// Создаем или проверяем workspace конфиг
	manager.CheckWorkspaceConfigOrCreate(*root)
	workspaceConfigPath := manager.GetWorkspaceConfigPath(*root)

	// Загружаем workspace конфиг
	workspaceConfig, err := configManager.LoadWorkspaceConfig(workspaceConfigPath)
	if err != nil {
		log.Fatalf("Ошибка загрузки workspace конфига: %v", err)
	}

	// Если workspaceId отсутствует, получаем его через API
	if workspaceConfig.WorkspaceID == "" {
		log.Println("Workspace ID не найден. Получение списка workspace...")

		serverURL := getServerURL()
		apiClient := workspace.NewAPIClient(serverURL, globalConfig.DeviceToken)

		// Интерактивный выбор workspace пользователем
		workspaceID, err := selectWorkspace(apiClient)
		if err != nil {
			log.Fatalf("Ошибка выбора workspace: %v", err)
		}

		// Сохраняем выбранный workspaceId в локальный конфиг
		workspaceConfig.WorkspaceID = workspaceID
		if err := configManager.SaveWorkspaceConfig(workspaceConfigPath, workspaceConfig); err != nil {
			log.Fatalf("Ошибка сохранения workspace конфига: %v", err)
		}

		log.Printf("Workspace ID успешно сохранен: %s", workspaceID)
	} else {
		log.Printf("Workspace ID найден: %s", workspaceConfig.WorkspaceID)
	}

	// Инициализация системы команд
	cmdManager := command.NewCommandManager()
	
	// Регистрация команд
	cmdManager.Register(&command.HelpCommand{})
	cmdManager.Register(&command.TasksCommand{})
	cmdManager.Register(&command.AnalyseCommand{})

	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	
	// Создаем контекст для команд
	cmdContext := &command.CommandContext{
		RootDir: *root,
		Reader:  reader,
		Writer:  writer,
	}

	for {
		fmt.Print("> ")

		input, err := reader.ReadString('\n')
		if err != nil {
			log.Printf("Ошибка чтения ввода: %v", err)
			continue
		}

		commandStr := strings.TrimSpace(input)
		
		// Специальная команда для выхода
		if commandStr == "\\q" || commandStr == "quit" || commandStr == "exit" {
			fmt.Println("Выход из приложения...")
			return
		}

		// Пропускаем пустые команды
		if commandStr == "" {
			continue
		}

		// Выполняем команду через менеджер
		err = cmdManager.Execute(commandStr, cmdContext)
		if err != nil {
			fmt.Fprintf(writer, "Ошибка: %v\n", err)
			writer.Flush()
		} else {
			writer.Flush()
		}
	}
}
