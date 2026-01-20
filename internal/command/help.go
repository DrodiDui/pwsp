package command

import (
	"fmt"
	"sort"
)

type HelpCommand struct{}

func (c *HelpCommand) Name() string {
	return "help"
}

func (c *HelpCommand) Description() string {
	return "Show this help message"
}

func (c *HelpCommand) Execute(args []string, context *CommandContext) error {
	// Если указана конкретная команда, показываем детальную справку
	if len(args) > 0 {
		cmdName := args[0]
		// Здесь можно получить команду из менеджера, но для простоты используем статичный список
		helpTexts := map[string]string{
			"help":    (&HelpCommand{}).Help(),
			"tasks":   (&TasksCommand{}).Help(),
			"analyse": (&AnalyseCommand{}).Help(),
		}
		
		if helpText, exists := helpTexts[cmdName]; exists {
			fmt.Fprintf(context.Writer, "%s\n", helpText)
		} else {
			fmt.Fprintf(context.Writer, "Команда '%s' не найдена.\n", cmdName)
		}
		return nil
	}

	// Показываем общий список команд
	fmt.Fprintln(context.Writer, "Available commands:")
	fmt.Fprintln(context.Writer)

	// Получаем команды из контекста, если доступен CommandManager
	// Для статичного списка используем базовые команды
	commands := map[string]string{
		"help":    "Show this help message",
		"tasks":   "Show available tasks and select one",
		"analyse": "Analyze project code structure (Java, Kotlin, Golang, TypeScript)",
		"\\q":     "Quit application",
	}

	// Сортируем ключи для красивого вывода
	var keys []string
	for k := range commands {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, cmd := range keys {
		fmt.Fprintf(context.Writer, "  %-10s - %s\n", cmd, commands[cmd])
	}

	fmt.Fprintln(context.Writer)
	fmt.Fprintln(context.Writer, "Use 'help <command>' for detailed help on a specific command.")
	return nil
}

func (c *HelpCommand) Help() string {
	return "Usage: help\nShow available commands with descriptions."
}
