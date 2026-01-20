package lsp

import (
	"regexp"
	"strings"
)

// analyzeJava анализирует Java файл
func (a *Analyzer) analyzeJava(content string, fileInfo *FileInfo) *FileInfo {
	lines := strings.Split(content, "\n")

	// Парсинг package
	packageRegex := regexp.MustCompile(`^\s*package\s+([\w.]+)\s*;`)
	importRegex := regexp.MustCompile(`^\s*import\s+(?:static\s+)?([\w.*]+)\s*;`)
	classRegex := regexp.MustCompile(`^\s*(?:public\s+|private\s+|protected\s+)?(?:abstract\s+|final\s+)?class\s+(\w+)(?:\s+extends\s+(\w+))?(?:\s+implements\s+([\w\s,]+))?\s*\{`)
	interfaceRegex := regexp.MustCompile(`^\s*(?:public\s+|private\s+|protected\s+)?interface\s+(\w+)(?:\s+extends\s+([\w\s,]+))?\s*\{`)
	methodRegex := regexp.MustCompile(`^\s*(?:public\s+|private\s+|protected\s+)?(?:static\s+)?(?:abstract\s+)?(?:final\s+)?(?:synchronized\s+)?(?:<[\w\s,<>?]+>\s+)?([\w<>?\[\]]+)\s+(\w+)\s*\(([^)]*)\)`)
	fieldRegex := regexp.MustCompile(`^\s*(?:public\s+|private\s+|protected\s+)?(?:static\s+)?(?:final\s+)?([\w<>?\[\]]+)\s+(\w+)\s*(?:=\s*[^;]+)?\s*;`)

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

		// Подсчет скобок для определения области видимости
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
			visibility := getVisibility(line)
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
			visibility := getVisibility(line)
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
				returnType := matches[1]
				methodName := matches[2]
				paramsStr := ""
				if len(matches) > 3 {
					paramsStr = matches[3]
				}

				params := parseJavaParams(paramsStr)
				visibility := getVisibility(line)
				isAsync := strings.Contains(line, "async")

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
					fieldType := matches[1]
					fieldName := matches[2]
					visibility := getVisibility(line)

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
		// В Java это обычно статические методы или функции в утилитных классах
		if !inClass && !inInterface {
			if matches := methodRegex.FindStringSubmatch(line); matches != nil {
				returnType := matches[1]
				methodName := matches[2]
				paramsStr := ""
				if len(matches) > 3 {
					paramsStr = matches[3]
				}

				params := parseJavaParams(paramsStr)
				visibility := getVisibility(line)
				isAsync := strings.Contains(line, "async")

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

// parseJavaParams парсит параметры Java метода
func parseJavaParams(paramsStr string) []Param {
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

		// Разделяем тип и имя
		words := strings.Fields(part)
		if len(words) >= 2 {
			paramType := words[0]
			paramName := words[1]
			params = append(params, Param{
				Name: paramName,
				Type: paramType,
			})
		}
	}

	return params
}

// getVisibility определяет видимость из строки
func getVisibility(line string) string {
	if strings.Contains(line, "public") {
		return "public"
	}
	if strings.Contains(line, "private") {
		return "private"
	}
	if strings.Contains(line, "protected") {
		return "protected"
	}
	return "package"
}
