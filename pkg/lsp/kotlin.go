package lsp

import (
	"regexp"
	"strings"
)

// analyzeKotlin анализирует Kotlin файл
func (a *Analyzer) analyzeKotlin(content string, fileInfo *FileInfo) *FileInfo {
	lines := strings.Split(content, "\n")

	// Парсинг package
	packageRegex := regexp.MustCompile(`^\s*package\s+([\w.]+)`)
	importRegex := regexp.MustCompile(`^\s*import\s+([\w.*]+)`)
	classRegex := regexp.MustCompile(`^\s*(?:public\s+|private\s+|protected\s+|internal\s+)?(?:open\s+|abstract\s+|data\s+|sealed\s+)?class\s+(\w+)(?:\s*\([^)]*\))?(?:\s*:\s*([\w\s,()]+))?\s*\{?`)
	interfaceRegex := regexp.MustCompile(`^\s*(?:public\s+|private\s+|protected\s+|internal\s+)?interface\s+(\w+)(?:\s*:\s*([\w\s,]+))?\s*\{?`)
	methodRegex := regexp.MustCompile(`^\s*(?:public\s+|private\s+|protected\s+|internal\s+)?(?:override\s+)?(?:suspend\s+)?fun\s+(\w+)\s*\(([^)]*)\)(?:\s*:\s*([\w<>?\[\]]+))?`)
	fieldRegex := regexp.MustCompile(`^\s*(?:public\s+|private\s+|protected\s+|internal\s+)?(?:val\s+|var\s+)(\w+)\s*:\s*([\w<>?\[\]]+)(?:\s*=\s*[^;]+)?`)

	var currentClass *Class
	var currentInterface *Interface
	braceCount := 0
	inClass := false
	inInterface := false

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
		if matches := importRegex.FindStringSubmatch(line); matches != nil {
			fileInfo.Imports = append(fileInfo.Imports, matches[1])
		}

		// Interface
		if matches := interfaceRegex.FindStringSubmatch(line); matches != nil {
			visibility := getVisibilityKotlin(line)
			interfaceName := matches[1]
			interfaces := []Interface{
				{
					Name:       interfaceName,
					Visibility: visibility,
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
			visibility := getVisibilityKotlin(line)
			className := matches[1]
			extends := ""
			implements := []string{}

			if len(matches) > 2 && matches[2] != "" {
				// Kotlin использует : для наследования и интерфейсов
				inheritance := strings.TrimSpace(matches[2])
				parts := strings.Split(inheritance, ",")
				for _, part := range parts {
					part = strings.TrimSpace(part)
					if strings.Contains(part, "(") {
						// Это вызов конструктора, пропускаем
						continue
					}
					if extends == "" {
						extends = part
					} else {
						implements = append(implements, part)
					}
				}
			}

			classes := []Class{
				{
					Name:       className,
					Visibility: visibility,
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

		// Методы в классе или интерфейсе
		if (inClass || inInterface) && braceCount > 0 {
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

				params := parseKotlinParams(paramsStr)
				visibility := getVisibilityKotlin(line)
				isAsync := strings.Contains(line, "suspend")

				method := Function{
					Name:       methodName,
					Visibility: visibility,
					ReturnType: returnType,
					Parameters: params,
					Line:       lineNum,
					IsAsync:    isAsync,
				}

				if inClass && currentClass != nil {
					currentClass.Methods = append(currentClass.Methods, method)
				} else if inInterface && currentInterface != nil {
					currentInterface.Methods = append(currentInterface.Methods, method)
				}
			}

			// Поля в классе
			if inClass && currentClass != nil {
				if matches := fieldRegex.FindStringSubmatch(line); matches != nil {
					fieldName := matches[1]
					fieldType := matches[2]
					visibility := getVisibilityKotlin(line)

					field := Field{
						Name:       fieldName,
						Type:       fieldType,
						Visibility: visibility,
						Line:       lineNum,
					}
					currentClass.Fields = append(currentClass.Fields, field)
				}
			}
		}

		// Функции на уровне пакета (вне классов и интерфейсов)
		// В Kotlin это top-level функции
		if !inClass && !inInterface {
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

				params := parseKotlinParams(paramsStr)
				visibility := getVisibilityKotlin(line)
				isAsync := strings.Contains(line, "suspend")

				function := Function{
					Name:       methodName,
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

// parseKotlinParams парсит параметры Kotlin функции
func parseKotlinParams(paramsStr string) []Param {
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

		// Формат: name: Type или name: Type = default
		if strings.Contains(part, ":") {
			nameType := strings.Split(part, ":")
			if len(nameType) >= 2 {
				paramName := strings.TrimSpace(nameType[0])
				paramType := strings.TrimSpace(nameType[1])
				// Убираем значение по умолчанию если есть
				if strings.Contains(paramType, "=") {
					paramType = strings.TrimSpace(strings.Split(paramType, "=")[0])
				}
				params = append(params, Param{
					Name: paramName,
					Type: paramType,
				})
			}
		}
	}

	return params
}

// getVisibilityKotlin определяет видимость из строки Kotlin
func getVisibilityKotlin(line string) string {
	if strings.Contains(line, "public") {
		return "public"
	}
	if strings.Contains(line, "private") {
		return "private"
	}
	if strings.Contains(line, "protected") {
		return "protected"
	}
	if strings.Contains(line, "internal") {
		return "internal"
	}
	return "public" // По умолчанию в Kotlin public
}
