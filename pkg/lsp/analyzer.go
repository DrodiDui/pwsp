package lsp

import (
	"fmt"
	"path/filepath"
)

// AnalyzeProject анализирует проект и сохраняет результаты в .pwsp
func AnalyzeProject(rootPath string) error {
	analyzer := NewAnalyzer(rootPath)
	
	structure, err := analyzer.Analyze()
	if err != nil {
		return fmt.Errorf("ошибка анализа проекта: %w", err)
	}

	if err := analyzer.Save(structure); err != nil {
		return fmt.Errorf("ошибка сохранения результатов: %w", err)
	}

	return nil
}

// GetAnalysisPath возвращает путь к файлу с результатами анализа
func GetAnalysisPath(rootPath string) string {
	return filepath.Join(rootPath, ".pwsp", "code-structure.toon")
}
