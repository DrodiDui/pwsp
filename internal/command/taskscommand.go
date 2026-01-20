package command

import (
	"fmt"
	"os"
	"os/exec"
	"pwsp/internal/api/task"
	"pwsp/internal/configs"
	"pwsp/internal/manager"
	"runtime"
	"strings"

	"github.com/eiannone/keyboard"
)

type TasksCommand struct{}

func (c *TasksCommand) Name() string {
	return "tasks"
}

func (c *TasksCommand) Description() string {
	return "Show available tasks and select one"
}

func (c *TasksCommand) Execute(args []string, context *CommandContext) error {
	configManager := configs.NewConfigManager()
	globalConfig, err := configManager.LoadGlobalConfig()
	if err != nil {
		return fmt.Errorf("ошибка загрузки глобального конфига: %w", err)
	}

	if globalConfig.DeviceToken == "" {
		return fmt.Errorf("device token не найден. Необходима авторизация")
	}

	// Получаем workspace конфиг
	root, err := manager.RootDir()
	if err != nil {
		return fmt.Errorf("ошибка чтения директории: %w", err)
	}

	workspaceConfigPath := manager.GetWorkspaceConfigPath(*root)
	workspaceConfig, err := configManager.LoadWorkspaceConfig(workspaceConfigPath)
	if err != nil {
		return fmt.Errorf("ошибка загрузки workspace конфига: %w", err)
	}

	if workspaceConfig.WorkspaceID == "" {
		return fmt.Errorf("workspace ID не найден. Необходимо выбрать workspace")
	}

	// Создаем API клиент для задач
	serverURL := getServerURL()
	taskClient := task.NewAPIClient(serverURL, globalConfig.DeviceToken)

	// Получаем список задач
	tasks, err := taskClient.GetTasks(workspaceConfig.WorkspaceID)
	if err != nil {
		return fmt.Errorf("ошибка получения списка задач: %w", err)
	}

	if len(tasks) == 0 {
		fmt.Fprintln(context.Writer, "Доступные задачи не найдены")
		return nil
	}

	// Если только одна задача, просто показываем её
	if len(tasks) == 1 {
		t := tasks[0]
		fmt.Fprintf(context.Writer, "\nНайдена одна задача: ID %d", t.ID)
		if t.Name != "" {
			fmt.Fprintf(context.Writer, " - %s", t.Name)
		}
		if t.Description != "" {
			fmt.Fprintf(context.Writer, "\nОписание: %s", t.Description)
		}
		fmt.Fprintln(context.Writer)
		return nil
	}

	// Интерактивный выбор задачи
	selectedTask, err := selectTask(tasks)
	if err != nil {
		return err
	}

	// Выводим информацию о выбранной задаче
	fmt.Fprintf(context.Writer, "\nВыбрана задача: ID %d", selectedTask.ID)
	if selectedTask.Name != "" {
		fmt.Fprintf(context.Writer, " - %s", selectedTask.Name)
	}
	if selectedTask.Description != "" {
		fmt.Fprintf(context.Writer, "\nОписание: %s", selectedTask.Description)
	}
	if selectedTask.Status != nil {
		fmt.Fprintf(context.Writer, "\nСтатус: %s", selectedTask.Status.Description)
	}
	fmt.Fprintln(context.Writer)

	return nil
}

func (c *TasksCommand) Help() string {
	return "Usage: tasks\nShow available tasks and select one interactively."
}

// getServerURL - получает URL сервера (аналогично main.go)
func getServerURL() string {
	serverURL := "http://192.168.0.101:10000"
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

// selectTask - интерактивный выбор задачи из списка с навигацией стрелками
func selectTask(tasks []task.Task) (task.Task, error) {
	// Инициализируем клавиатуру
	err := keyboard.Open()
	if err != nil {
		return task.Task{}, fmt.Errorf("ошибка инициализации клавиатуры: %w", err)
	}
	defer keyboard.Close()

	selectedIndex := 0

	// Функция для отрисовки меню
	renderMenu := func() {
		clearScreen()
		fmt.Println(strings.Repeat("=", 70))
		fmt.Println("  Выберите задачу (↑/↓ - навигация, Пробел/Enter - выбор, Esc - отмена)")
		fmt.Println(strings.Repeat("=", 70))
		fmt.Println()

		for i, t := range tasks {
			// Выделяем выбранный элемент
			if i == selectedIndex {
				reverseStyle()
				fmt.Print("▶ ")
			} else {
				fmt.Print("  ")
			}

			// Отображаем ID задачи
			fmt.Printf("ID: %d", t.ID)
			resetStyle()

			// Отображаем название, если есть
			if t.Name != "" {
				fmt.Printf(" - %s", t.Name)
			}

			// Отображаем статус, если есть
			if t.Status != nil {
				fmt.Printf(" [%s]", t.Status.Description)
			}

			fmt.Println()

			// Отображаем описание, если есть (с отступом)
			if t.Description != "" {
				fmt.Printf("    %s\n", t.Description)
			}
		}
		fmt.Println()
		fmt.Println("Используйте стрелки ↑/↓ для навигации, Пробел или Enter для выбора, Esc для отмены")
	}

	// Первоначальная отрисовка
	renderMenu()

	// Читаем нажатия клавиш
	for {
		char, key, err := keyboard.GetKey()
		if err != nil {
			return task.Task{}, fmt.Errorf("ошибка чтения клавиши: %w", err)
		}

		// Обработка клавиш
		switch {
		case key == keyboard.KeyArrowUp:
			if selectedIndex > 0 {
				selectedIndex--
				renderMenu()
			}
		case key == keyboard.KeyArrowDown:
			if selectedIndex < len(tasks)-1 {
				selectedIndex++
				renderMenu()
			}
		case key == keyboard.KeyEnter || key == keyboard.KeySpace || char == ' ':
			// Выбор подтвержден
			clearScreen()
			selectedTask := tasks[selectedIndex]
			return selectedTask, nil
		case key == keyboard.KeyEsc:
			// Выход без выбора
			clearScreen()
			return task.Task{}, fmt.Errorf("выбор отменен")
		}
	}
}
