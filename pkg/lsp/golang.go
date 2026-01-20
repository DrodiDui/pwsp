package lsp

import (
	"regexp"
	"strings"
)

// analyzeGo анализирует Go файл
func (a *Analyzer) analyzeGo(content string, fileInfo *FileInfo) *FileInfo {
	lines := strings.Split(content, "\n")

	// Парсинг package
	packageRegex := regexp.MustCompile(`^\s*package\s+(\w+)`)
	importRegex := regexp.MustCompile(`^\s*import\s+(?:"([^"]+)"|\(([^)]+)\)|(\S+))`)
	importSingleRegex := regexp.MustCompile(`^\s*"([^"]+)"`)
	typeStructRegex := regexp.MustCompile(`^\s*type\s+(\w+)\s+struct\s*\{`)
	typeInterfaceRegex := regexp.MustCompile(`^\s*type\s+(\w+)\s+interface\s*\{`)
	// Регулярное выражение для функций: func [receiver] name(params) [returnType]
	// Улучшено для поддержки различных типов возвращаемых значений
	funcRegex := regexp.MustCompile(`^\s*func\s+(?:\([^)]+\)\s+)?(\w+)\s*\(([^)]*)\)(?:\s+([\w\[\]{}*.,\s]+))?`)
	fieldRegex := regexp.MustCompile(`^\s*(\w+)\s+([\w\[\]{}*]+)\s*(?:` + "`" + `[^` + "`" + `]*` + "`" + `)?`)

	var currentClass *Class
	var currentInterface *Interface
	braceCount := 0
	inStruct := false
	inInterface := false
	inImportBlock := false

	for i, line := range lines {
		lineNum := i + 1
		trimmed := strings.TrimSpace(line)

		// Пропускаем комментарии
		if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*") {
			continue
		}

		// Подсчет скобок
		braceCount += strings.Count(line, "{") - strings.Count(line, "}")

		// Package
		if matches := packageRegex.FindStringSubmatch(line); matches != nil {
			fileInfo.Package = matches[1]
		}

		// Imports
		if strings.HasPrefix(trimmed, "import") {
			if strings.Contains(line, "(") {
				inImportBlock = true
				continue
			} else if matches := importRegex.FindStringSubmatch(line); matches != nil {
				if matches[1] != "" {
					fileInfo.Imports = append(fileInfo.Imports, matches[1])
				} else if matches[4] != "" {
					fileInfo.Imports = append(fileInfo.Imports, matches[4])
				}
			}
		}

		if inImportBlock {
			if matches := importSingleRegex.FindStringSubmatch(line); matches != nil {
				fileInfo.Imports = append(fileInfo.Imports, matches[1])
			}
			if strings.Contains(line, ")") {
				inImportBlock = false
			}
			continue
		}

		// Interface
		if matches := typeInterfaceRegex.FindStringSubmatch(line); matches != nil {
			interfaceName := matches[1]
			interfaces := []Interface{
				{
					Name:       interfaceName,
					Visibility: getVisibilityGo(interfaceName),
					Line:       lineNum,
					Methods:    []Function{},
				},
			}
			fileInfo.Interfaces = append(fileInfo.Interfaces, interfaces...)
			currentInterface = &fileInfo.Interfaces[len(fileInfo.Interfaces)-1]
			inInterface = true
			inStruct = false
			continue
		}

		// Struct (класс в Go)
		if matches := typeStructRegex.FindStringSubmatch(line); matches != nil {
			structName := matches[1]
			classes := []Class{
				{
					Name:       structName,
					Visibility: getVisibilityGo(structName),
					Line:       lineNum,
					Methods:    []Function{},
					Fields:     []Field{},
				},
			}
			fileInfo.Classes = append(fileInfo.Classes, classes...)
			currentClass = &fileInfo.Classes[len(fileInfo.Classes)-1]
			inStruct = true
			inInterface = false
			continue
		}

		// Методы в интерфейсе
		if inInterface && currentInterface != nil && braceCount > 0 {
			if matches := funcRegex.FindStringSubmatch(line); matches != nil {
				methodName := matches[1]
				paramsStr := ""
				returnType := ""
				if len(matches) > 2 {
					paramsStr = matches[2]
				}
				if len(matches) > 3 {
					returnType = matches[3]
				}

				params := parseGoParams(paramsStr)
				method := Function{
					Name:       methodName,
					Visibility: "public",
					ReturnType: returnType,
					Parameters: params,
					Line:       lineNum,
				}
				currentInterface.Methods = append(currentInterface.Methods, method)
			}
		}

		// Поля в struct
		if inStruct && currentClass != nil && braceCount > 0 {
			if matches := fieldRegex.FindStringSubmatch(line); matches != nil {
				fieldName := matches[1]
				fieldType := matches[2]
				field := Field{
					Name:       fieldName,
					Type:       fieldType,
					Visibility: getVisibilityGo(fieldName),
					Line:       lineNum,
				}
				currentClass.Fields = append(currentClass.Fields, field)
			}
		}

		// Функции (не методы) - проверяем только что мы не внутри struct/interface
		// и что это не метод с receiver
		if !inStruct && !inInterface {
			if matches := funcRegex.FindStringSubmatch(line); matches != nil {
				// Пропускаем методы (функции с receiver)
				if !strings.Contains(line, "func (") {
					funcName := matches[1]
					paramsStr := ""
					returnType := ""
					if len(matches) > 2 {
						paramsStr = matches[2]
					}
					if len(matches) > 3 {
						returnType = matches[3]
					}

					params := parseGoParams(paramsStr)
					function := Function{
						Name:       funcName,
						Visibility: getVisibilityGo(funcName),
						ReturnType: returnType,
						Parameters: params,
						Line:       lineNum,
					}
					fileInfo.Functions = append(fileInfo.Functions, function)
				}
			}
		}

		// Выход из struct/interface
		if braceCount == 0 {
			if inStruct {
				inStruct = false
				currentClass = nil
			}
			if inInterface {
				inInterface = false
				currentInterface = nil
			}
		}
	}

	return fileInfo
}

// parseGoParams парсит параметры Go функции
func parseGoParams(paramsStr string) []Param {
	if paramsStr == "" {
		return []Param{}
	}

	params := []Param{}
	parts := strings.Split(paramsStr, ",")
	var currentType string
	var currentNames []string

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		words := strings.Fields(part)
		if len(words) == 0 {
			continue
		}

		// Если есть тип (последнее слово может быть типом)
		if len(words) >= 2 {
			// Проверяем, является ли последнее слово типом
			lastWord := words[len(words)-1]
			if isGoType(lastWord) {
				currentType = lastWord
				currentNames = words[:len(words)-1]
			} else {
				// Формат: name type
				if len(words) == 2 {
					params = append(params, Param{
						Name: words[0],
						Type: words[1],
					})
				}
				continue
			}
		} else if len(words) == 1 {
			// Может быть продолжением предыдущего типа или именем
			if currentType != "" {
				currentNames = append(currentNames, words[0])
			}
		}

		// Добавляем параметры с текущим типом
		for _, name := range currentNames {
			params = append(params, Param{
				Name: name,
				Type: currentType,
			})
		}
		currentNames = []string{}
		currentType = ""
	}

	return params
}

// isGoType проверяет, является ли строка типом Go
func isGoType(s string) bool {
	types := []string{"string", "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64",
		"float32", "float64", "bool", "byte", "rune", "error", "interface{}", "map", "slice", "chan"}
	for _, t := range types {
		if s == t || strings.HasPrefix(s, "[]") || strings.HasPrefix(s, "*") || strings.HasPrefix(s, "map[") {
			return true
		}
	}
	return false
}

// getVisibilityGo определяет видимость в Go (по первой букве)
func getVisibilityGo(name string) string {
	if len(name) == 0 {
		return "private"
	}
	if name[0] >= 'A' && name[0] <= 'Z' {
		return "public"
	}
	return "private"
}
