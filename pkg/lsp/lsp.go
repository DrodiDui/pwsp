package lsp

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/toon-format/toon-go"
)

// CodeStructure представляет структуру кода проекта
type CodeStructure struct {
	Language string      `json:"language"`
	Files    []FileInfo  `json:"files"`
	Summary  ProjectSummary `json:"summary"`
}

// FileInfo содержит информацию о файле
type FileInfo struct {
	Path        string      `json:"path"`
	Language    string      `json:"language"`
	Classes     []Class     `json:"classes,omitempty"`
	Functions   []Function  `json:"functions,omitempty"`
	Interfaces  []Interface `json:"interfaces,omitempty"`
	Imports     []string    `json:"imports,omitempty"`
	Package     string      `json:"package,omitempty"`
	LinesOfCode int         `json:"lines_of_code"`
}

// Class представляет класс
type Class struct {
	Name       string     `json:"name"`
	Visibility string     `json:"visibility,omitempty"`
	Methods    []Function `json:"methods,omitempty"`
	Fields     []Field    `json:"fields,omitempty"`
	Line       int        `json:"line"`
	Extends    string     `json:"extends,omitempty"`
	Implements []string   `json:"implements,omitempty"`
}

// Interface представляет интерфейс
type Interface struct {
	Name       string     `json:"name"`
	Visibility string     `json:"visibility,omitempty"`
	Methods    []Function `json:"methods,omitempty"`
	Line       int        `json:"line"`
}

// Function представляет функцию или метод
type Function struct {
	Name       string   `json:"name"`
	Visibility string   `json:"visibility,omitempty"`
	ReturnType string   `json:"return_type,omitempty"`
	Parameters []Param  `json:"parameters,omitempty"`
	Line       int      `json:"line"`
	IsAsync    bool     `json:"is_async,omitempty"`
}

// Field представляет поле класса
type Field struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	Visibility string `json:"visibility,omitempty"`
	Line       int    `json:"line"`
}

// Param представляет параметр функции
type Param struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// ProjectSummary содержит сводную информацию о проекте
type ProjectSummary struct {
	TotalFiles      int            `json:"total_files"`
	TotalClasses    int            `json:"total_classes"`
	TotalFunctions  int            `json:"total_functions"`
	TotalInterfaces int            `json:"total_interfaces"`
	TotalLines      int            `json:"total_lines"`
	Languages       map[string]int `json:"languages"`
}

// Analyzer представляет LSP анализатор
type Analyzer struct {
	rootPath string
}

// NewAnalyzer создает новый анализатор
func NewAnalyzer(rootPath string) *Analyzer {
	return &Analyzer{
		rootPath: rootPath,
	}
}

// Analyze анализирует проект и возвращает структуру кода
func (a *Analyzer) Analyze() (*CodeStructure, error) {
	structure := &CodeStructure{
		Files:   []FileInfo{},
		Summary: ProjectSummary{
			Languages: make(map[string]int),
		},
	}

	err := filepath.Walk(a.rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Пропускаем скрытые директории и .pwsp
		if info.IsDir() {
			if strings.HasPrefix(info.Name(), ".") && info.Name() != "." {
				return filepath.SkipDir
			}
			return nil
		}

		// Определяем язык по расширению
		ext := filepath.Ext(path)
		language := getLanguageByExtension(ext)
		if language == "" {
			return nil
		}

		// Читаем файл
		content, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		// Анализируем файл
		fileInfo := a.analyzeFile(path, language, string(content))
		if fileInfo != nil {
			structure.Files = append(structure.Files, *fileInfo)
			structure.Summary.TotalFiles++
			structure.Summary.TotalLines += fileInfo.LinesOfCode
			structure.Summary.Languages[language]++
			// Классы и интерфейсы считаем здесь, функции будут пересчитаны в финальном цикле
			structure.Summary.TotalClasses += len(fileInfo.Classes)
			structure.Summary.TotalInterfaces += len(fileInfo.Interfaces)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("ошибка анализа проекта: %w", err)
	}

	// Определяем основной язык проекта
	if len(structure.Summary.Languages) > 0 {
		maxCount := 0
		for lang, count := range structure.Summary.Languages {
			if count > maxCount {
				maxCount = count
				structure.Language = lang
			}
		}
	}

	// Пересчитываем итоговую статистику, включая методы в классах и интерфейсах
	structure.Summary.TotalClasses = 0
	structure.Summary.TotalFunctions = 0
	structure.Summary.TotalInterfaces = 0
	for _, file := range structure.Files {
		structure.Summary.TotalClasses += len(file.Classes)
		structure.Summary.TotalInterfaces += len(file.Interfaces)
		
		// Считаем отдельные функции
		structure.Summary.TotalFunctions += len(file.Functions)
		
		// Считаем методы в классах
		for _, class := range file.Classes {
			structure.Summary.TotalFunctions += len(class.Methods)
		}
		
		// Считаем методы в интерфейсах
		for _, iface := range file.Interfaces {
			structure.Summary.TotalFunctions += len(iface.Methods)
		}
	}

	return structure, nil
}

// analyzeFile анализирует отдельный файл
func (a *Analyzer) analyzeFile(path, language, content string) *FileInfo {
	fileInfo := &FileInfo{
		Path:     getRelativePath(a.rootPath, path),
		Language: language,
	}

	lines := strings.Split(content, "\n")
	fileInfo.LinesOfCode = len(lines)

	switch language {
	case "java":
		return a.analyzeJava(content, fileInfo)
	case "kotlin":
		return a.analyzeKotlin(content, fileInfo)
	case "go":
		return a.analyzeGo(content, fileInfo)
	case "typescript":
		return a.analyzeTypeScript(content, fileInfo)
	default:
		return nil
	}
}

// Save сохраняет структуру кода в файл в директории .pwsp в формате TOON
func (a *Analyzer) Save(structure *CodeStructure) error {
	pwspDir := filepath.Join(a.rootPath, ".pwsp")
	if err := os.MkdirAll(pwspDir, 0755); err != nil {
		return fmt.Errorf("ошибка создания директории .pwsp: %w", err)
	}

	outputPath := filepath.Join(pwspDir, "code-structure.toon")
	
	// Сериализуем в TOON с отступами для читаемости
	data, err := toon.Marshal(structure, toon.WithIndent(2))
	if err != nil {
		return fmt.Errorf("ошибка сериализации структуры в TOON: %w", err)
	}

	if err := os.WriteFile(outputPath, data, 0644); err != nil {
		return fmt.Errorf("ошибка сохранения файла: %w", err)
	}

	return nil
}

// getLanguageByExtension определяет язык по расширению файла
func getLanguageByExtension(ext string) string {
	switch ext {
	case ".java":
		return "java"
	case ".kt", ".kts":
		return "kotlin"
	case ".go":
		return "go"
	case ".ts", ".tsx":
		return "typescript"
	default:
		return ""
	}
}

// getRelativePath возвращает относительный путь от корня
func getRelativePath(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return rel
}
