package manager

import (
	"log"
	"os"
	"sort"
)

type DirStruct struct {
	FileName string
	FileType string
}

func RootDir() (*string, error) {
	root, err := os.Getwd()
	if err != nil {
		log.Printf("Failed to read current dir: %v", err)
		return nil, err
	}

	log.Printf("Current working directory: %s", root)
	return &root, nil
}

func DirTree(root string) ([]DirStruct, error) {
	files, err := os.ReadDir(root)
	if err != nil {
		log.Printf("Failed to read files from %s: %v", root, err)
		return nil, err
	}

	// Сортировка: сначала директории, потом файлы, внутри групп - по алфавиту
	sort.Slice(files, func(i, j int) bool {
		// Если оба элемента - директории или оба - файлы
		if files[i].IsDir() == files[j].IsDir() {
			// Сортируем по имени
			return files[i].Name() < files[j].Name()
		}
		// Если i - директория, а j - файл, то i должен быть раньше
		return files[i].IsDir()
	})

	tree := []DirStruct{}
	for _, file := range files {
		if file.IsDir() {
			tree = append(tree, DirStruct{file.Name(), "DIR"})
		} else {
			tree = append(tree, DirStruct{file.Name(), "FILE"})
		}
	}

	return tree, nil
}
