package command

import (
	"fmt"
	"pwsp/internal/manager"
	"pwsp/pkg/lsp"
)

type AnalyseCommand struct{}

func (c *AnalyseCommand) Name() string {
	return "analyse"
}

func (c *AnalyseCommand) Description() string {
	return "Analyze project code structure (Java, Kotlin, Golang, TypeScript)"
}

func (c *AnalyseCommand) Execute(args []string, context *CommandContext) error {
	// Получаем корневую директорию
	root, err := manager.RootDir()
	if err != nil {
		return fmt.Errorf("ошибка получения корневой директории: %w", err)
	}

	fmt.Fprintln(context.Writer, "Начинаю анализ проекта...")
	fmt.Fprintf(context.Writer, "Директория: %s\n", *root)

	// Выполняем анализ
	analyzer := lsp.NewAnalyzer(*root)
	structure, err := analyzer.Analyze()
	if err != nil {
		return fmt.Errorf("ошибка анализа проекта: %w", err)
	}

	// Сохраняем результаты
	err = analyzer.Save(structure)
	if err != nil {
		return fmt.Errorf("ошибка сохранения результатов: %w", err)
	}

	// Получаем путь к результатам
	analysisPath := lsp.GetAnalysisPath(*root)
	fmt.Fprintf(context.Writer, "Анализ завершен успешно!\n")
	fmt.Fprintf(context.Writer, "Результаты сохранены в: %s\n", analysisPath)

	fmt.Fprintln(context.Writer, "\nСтатистика проекта:")
	fmt.Fprintf(context.Writer, "  Основной язык: %s\n", structure.Language)
	fmt.Fprintf(context.Writer, "  Всего файлов: %d\n", structure.Summary.TotalFiles)
	fmt.Fprintf(context.Writer, "  Всего классов: %d\n", structure.Summary.TotalClasses)
	fmt.Fprintf(context.Writer, "  Всего интерфейсов: %d\n", structure.Summary.TotalInterfaces)
	fmt.Fprintf(context.Writer, "  Всего функций: %d\n", structure.Summary.TotalFunctions)
	fmt.Fprintf(context.Writer, "  Всего строк кода: %d\n", structure.Summary.TotalLines)
	fmt.Fprintln(context.Writer, "\nЯзыки в проекте:")
	for lang, count := range structure.Summary.Languages {
		fmt.Fprintf(context.Writer, "  %s: %d файлов\n", lang, count)
	}

	return nil
}

func (c *AnalyseCommand) Help() string {
	return `Usage: analyse

Analyze project code structure for supported languages:
  - Java (.java)
  - Kotlin (.kt, .kts)
  - Golang (.go)
  - TypeScript (.ts, .tsx)

Results are saved to .pwsp/code-structure.toon`
}
