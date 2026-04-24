package handlers

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

const (
	maxMemorySize = 10 << 20
)

var (
	uploadDir string
	resultDir string
	// uploadsRoot - корневая директория для безопасной работы с загруженными файлами
	uploadsRoot *os.Root
)

// Создаём директории при старте
// Открываем корень для безопасной работы с файлами
func create() error {
	var err error

	uploadDir, err = filepath.Abs("upload")
	if err != nil {
		return fmt.Errorf("Не удалось получить полный путь директории: %v", err)
	}
	resultDir, err = filepath.Abs("result")
	if err != nil {
		return fmt.Errorf("Не удалось получить полный путь директории: %v", err)
	}
	err = os.MkdirAll(uploadDir, 0755)
	if err != nil {
		return fmt.Errorf("Не удалось создать директорию %s: %v", uploadDir, err)
	}
	err = os.MkdirAll(resultDir, 0755)
	if err != nil {
		return fmt.Errorf("Не удалось создать директорию %s: %v", resultDir, err)
	}

	uploadsRoot, err = os.OpenRoot(uploadDir)
	if err != nil {
		return fmt.Errorf("Не удалось открыть корень директории %s: %v", uploadDir, err)
	}
	return nil
}

// UploadFile обрабатывает загрузку файла, конвертирует его и отдаёт результат на скачивание
func UploadFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Метод не разрешён", http.StatusInternalServerError)
		return
	}
	err := create()
	if err != nil {
		log.Printf("%v", err)
		http.Error(w, "Не удалось загрузить приложение", http.StatusInternalServerError)
		return
	}
	err = r.ParseMultipartForm(maxMemorySize)
	if err != nil {
		log.Printf("Файл слишком большой или форма повреждена: %v", err)
		http.Error(w, "Файл слишком большой или форма повреждена", http.StatusInternalServerError)
		return
	}

	file, handler, err := r.FormFile("myFile")
	if err != nil {
		log.Printf("Не удалось получить файл из формы: %v", err)
		http.Error(w, "Не удалось получить файл из формы", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	dst, err := uploadsRoot.Create(handler.Filename)
	if err != nil {
		log.Printf("Ошибка создания файла в uploads: %v", err)
		http.Error(w, "Не удалось сохранить файл", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	// копируем содержимое загруженного файла в новый файл
	_, err = io.Copy(dst, file)
	if err != nil {
		log.Printf("Ошибка копирования файла: %v", err)
		http.Error(w, "Не удалось записать файл", http.StatusInternalServerError)
		return
	}

	// Создаём временный файл с уникальным именем (без пробелов)
	timestamp := time.Now().UTC().Format("2006-01-02_15-04-05")
	resultFileName := fmt.Sprintf("%s%s", timestamp, filepath.Ext(dst.Name()))
	resultFilePath := filepath.Join(resultDir, resultFileName)

	resultFile, err := os.OpenFile(resultFilePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0755)
	if err != nil {
		log.Printf("Ошибка создания временного файла: %v", err)
		http.Error(w, "Не удалось создать файл результата", http.StatusInternalServerError)
		return
	}
	defer resultFile.Close()

	loadFile, err := os.OpenFile(dst.Name(), os.O_RDONLY, 07555)
	if err != nil {
		fmt.Print(err)
	}

	// Читаем загруженный файл построчно, конвертируем и пишем в результат
	scanner := bufio.NewScanner(loadFile)
	for scanner.Scan() {
		converted := service.ConvertString(scanner.Text())
		_, err := fmt.Fprintln(resultFile, converted)
		if err != nil {
			log.Printf("Ошибка записи в результат: %v", err)
			http.Error(w, "Ошибка обработки данных", http.StatusInternalServerError)
			return
		}
	}
	if err := scanner.Err(); err != nil {
		log.Printf("Ошибка чтения файла: %v", err)
		http.Error(w, "Ошибка чтения файла", http.StatusInternalServerError)
		return
	}

	// Отдаём файл результата на скачивание
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", resultFileName))
	http.ServeFile(w, r, resultFilePath)
}

// GetPage отдаёт статическую HTML-страницу
func GetPage(w http.ResponseWriter, r *http.Request) {
	pagePath := "index.html"
	if _, err := os.Stat(pagePath); os.IsNotExist(err) {
		log.Printf("Файл %s не существует", pagePath)
		http.Error(w, "Страница не найдена", http.StatusInternalServerError)
		return
	}
	http.ServeFile(w, r, pagePath)
}
