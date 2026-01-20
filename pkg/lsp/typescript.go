package lsp

import (
	"regexp"
	"strings"
)

// analyzeTypeScript анализирует TypeScript файл
func (a *Analyzer) analyzeTypeScript(content string, fileInfo *FileInfo) *FileInfo {
	lines := strings.Split(content, "\n")

	// Парсинг imports
	importRegex := regexp.MustCompile(`^\s*import\s+(?:(?:\*\s+as\s+)?\w+\s+from\s+)?["']([^"']+)["']|import\s+\{([^}]+)\}\s+from\s+["']([^"']+)["']`)
	classRegex := regexp.MustCompile(`^\s*(?:export\s+)?(?:public\s+|private\s+|protected\s+)?(?:abstract\s+)?class\s+(\w+)(?:\s+extends\s+(\w+))?(?:\s+implements\s+([\w\s,]+))?\s*\{`)
	interfaceRegex := regexp.MustCompile(`^\s*(?:export\s+)?interface\s+(\w+)(?:\s+extends\s+([\w\s,{}]+))?\s*\{`)
	// Улучшены регулярные выражения для поддержки более сложных типов возвращаемых значений
	functionRegex := regexp.MustCompile(`^\s*(?:export\s+)?(?:public\s+|private\s+|protected\s+)?(?:async\s+)?(?:static\s+)?(?:function\s+)?(\w+)\s*\(([^)]*)\)(?:\s*:\s*([\w<>?\[\]{}|.,\s]+))?`)
	arrowFunctionRegex := regexp.MustCompile(`^\s*(?:export\s+)?(?:const|let|var)\s+(\w+)\s*[:=]\s*(?:async\s+)?\(([^)]*)\)\s*(?::\s*([\w<>?\[\]{}|.,\s]+))?\s*=>`)
	methodRegex := regexp.MustCompile(`^\s*(?:public\s+|private\s+|protected\s+)?(?:async\s+)?(?:static\s+)?(\w+)\s*\(([^)]*)\)(?:\s*:\s*([\w<>?\[\]{}|.,\s]+))?`)
	fieldRegex := regexp.MustCompile(`^\s*(?:public\s+|private\s+|protected\s+)?(?:readonly\s+)?(?:static\s+)?(?:const|let|var)?\s*(\w+)(?:\s*:\s*([\w<>?\[\]{}|]+))?(?:\s*=\s*[^;]+)?\s*;?`)

	var currentClass *Class
	var currentInterface *Interface
	braceCount := 0
	inClass := false
	inInterface := false

	for i, line := range lines {
		lineNum := i + 1
		trimmed := strings.TrimSpace(line)

		// Пропускаем комментарии
		if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*") || strings.HasPrefix(trimmed, "*") {
			continue
		}

		// Подсчет скобок
		braceCount += strings.Count(line, "{") - strings.Count(line, "}")

		// Imports
		if matches := importRegex.FindStringSubmatch(line); matches != nil {
			importPath := ""
			if matches[1] != "" {
				importPath = matches[1]
			} else if matches[3] != "" {
				importPath = matches[3]
			}
			if importPath != "" {
				fileInfo.Imports = append(fileInfo.Imports, importPath)
			}
		}

		// Interface
		if matches := interfaceRegex.FindStringSubmatch(line); matches != nil {
			interfaceName := matches[1]
			interfaces := []Interface{
				{
					Name:       interfaceName,
					Visibility: getVisibilityTypeScript(line, interfaceName),
					Line:       lineNum,
					Methods:    []Function{},
				},
			}
			fileInfo.Interfaces = append(fileInfo.Interfaces, interfaces...)
			currentInterface = &fileInfo.Interfaces[len(fileInfo.Interfaces)-1]
			inInterface = true
			inClass = false
			continue
		}

		// Class
		if matches := classRegex.FindStringSubmatch(line); matches != nil {
			className := matches[1]
			extends := ""
			if len(matches) > 2 && matches[2] != "" {
				extends = matches[2]
			}
			implements := []string{}
			if len(matches) > 3 && matches[3] != "" {
				implements = strings.Split(strings.ReplaceAll(matches[3], " ", ""), ",")
			}

			classes := []Class{
				{
					Name:       className,
					Visibility: getVisibilityTypeScript(line, className),
					Extends:    extends,
					Implements: implements,
					Line:       lineNum,
					Methods:    []Function{},
					Fields:     []Field{},
				},
			}
			fileInfo.Classes = append(fileInfo.Classes, classes...)
			currentClass = &fileInfo.Classes[len(fileInfo.Classes)-1]
			inClass = true
			inInterface = false
			continue
		}

		// Методы в классе
		if inClass && currentClass != nil && braceCount > 0 {
			if matches := methodRegex.FindStringSubmatch(line); matches != nil {
				methodName := matches[1]
				paramsStr := ""
				returnType := ""
				if len(matches) > 2 {
					paramsStr = matches[2]
				}
				if len(matches) > 3 {
					returnType = matches[3]
				}

				params := parseTypeScriptParams(paramsStr)
				visibility := getVisibilityTypeScript(line, methodName)
				isAsync := strings.Contains(line, "async")

				method := Function{
					Name:       methodName,
					Visibility: visibility,
					ReturnType: returnType,
					Parameters: params,
					Line:       lineNum,
					IsAsync:    isAsync,
				}
				currentClass.Methods = append(currentClass.Methods, method)
			}

			// Поля в классе
			if matches := fieldRegex.FindStringSubmatch(line); matches != nil {
				fieldName := matches[1]
				fieldType := ""
				if len(matches) > 2 {
					fieldType = matches[2]
				}
				visibility := getVisibilityTypeScript(line, fieldName)

				field := Field{
					Name:       fieldName,
					Type:       fieldType,
					Visibility: visibility,
					Line:       lineNum,
				}
				currentClass.Fields = append(currentClass.Fields, field)
			}
		}

		// Методы в интерфейсе
		if inInterface && currentInterface != nil && braceCount > 0 {
			if matches := methodRegex.FindStringSubmatch(line); matches != nil {
				methodName := matches[1]
				paramsStr := ""
				returnType := ""
				if len(matches) > 2 {
					paramsStr = matches[2]
				}
				if len(matches) > 3 {
					returnType = matches[3]
				}

				params := parseTypeScriptParams(paramsStr)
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

		// Функции (не методы)
		if !inClass && !inInterface {
			if matches := functionRegex.FindStringSubmatch(line); matches != nil {
				funcName := matches[1]
				paramsStr := ""
				returnType := ""
				if len(matches) > 2 {
					paramsStr = matches[2]
				}
				if len(matches) > 3 {
					returnType = matches[3]
				}

				params := parseTypeScriptParams(paramsStr)
				visibility := getVisibilityTypeScript(line, funcName)
				isAsync := strings.Contains(line, "async")

				function := Function{
					Name:       funcName,
					Visibility: visibility,
					ReturnType: returnType,
					Parameters: params,
					Line:       lineNum,
					IsAsync:    isAsync,
				}
				fileInfo.Functions = append(fileInfo.Functions, function)
			} else if matches := arrowFunctionRegex.FindStringSubmatch(line); matches != nil {
				funcName := matches[1]
				paramsStr := ""
				returnType := ""
				if len(matches) > 2 {
					paramsStr = matches[2]
				}
				if len(matches) > 3 {
					returnType = matches[3]
				}

				params := parseTypeScriptParams(paramsStr)
				visibility := getVisibilityTypeScript(line, funcName)
				isAsync := strings.Contains(line, "async")

				function := Function{
					Name:       funcName,
					Visibility: visibility,
					ReturnType: returnType,
					Parameters: params,
					Line:       lineNum,
					IsAsync:    isAsync,
				}
				fileInfo.Functions = append(fileInfo.Functions, function)
			}
		}

		// Выход из класса/интерфейса
		if braceCount == 0 {
			if inClass {
				inClass = false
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

// parseTypeScriptParams парсит параметры TypeScript функции
func parseTypeScriptParams(paramsStr string) []Param {
	if paramsStr == "" {
		return []Param{}
	}

	params := []Param{}
	parts := strings.Split(paramsStr, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		// Формат: name: Type или name?: Type или ...name: Type[]
		part = strings.TrimPrefix(part, "...")
		if strings.Contains(part, ":") {
			nameType := strings.Split(part, ":")
			if len(nameType) >= 2 {
				paramName := strings.TrimSpace(strings.TrimSuffix(nameType[0], "?"))
				paramType := strings.TrimSpace(nameType[1])
				params = append(params, Param{
					Name: paramName,
					Type: paramType,
				})
			}
		} else {
			// Параметр без типа
			paramName := strings.TrimSuffix(part, "?")
			params = append(params, Param{
				Name: paramName,
				Type: "any",
			})
		}
	}

	return params
}

// getVisibilityTypeScript определяет видимость из строки TypeScript
func getVisibilityTypeScript(line, name string) string {
	if strings.Contains(line, "export") {
		return "public"
	}
	if strings.Contains(line, "private") {
		return "private"
	}
	if strings.Contains(line, "protected") {
		return "protected"
	}
	// В TypeScript по умолчанию public, если экспортируется
	if strings.Contains(line, "export") {
		return "public"
	}
	return "private"
}
