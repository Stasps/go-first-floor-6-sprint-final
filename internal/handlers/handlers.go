// Package handlers предоставляет HTTP-обработчики для веб-интерфейса конвертера азбуки Морзе.
//
// Содержит два хендлера:
//   - GetIndex — отдаёт HTML-страницу с формой загрузки файлов.
//   - UploadFile — принимает файл через форму, конвертирует его содержимое
//     (текст ↔ код Морзе) и сохраняет результат в новый файл.
package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// GetIndex обрабатывает GET-запросы к корневому эндпоинту "/".
//
// Отдаёт клиенту HTML-страницу из файла index.html, расположенного в корне проекта.
// При ошибке (например, файл не найден) возвращает HTTP-ошибку 500.
func GetIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./index.html")
}

// UploadFile обрабатывает POST-запросы к эндпоинту "/upload".
//
// Читает загруженный файл из формы, определяет его тип (текст или код Морзе),
// конвертирует в противоположный формат и сохраняет результат в новый файл.
//
// Возвращает JSON-ответ вида: {"filename": "имя_файла", "message": "файл создан"}
// или ошибку с кодом 500.
func UploadFile(w http.ResponseWriter, r *http.Request) {
	// Парсинг формы
	err := r.ParseMultipartForm(10 << 20) //не более 10 мб
	if err != nil {
		http.Error(w, "Unable to parse form", http.StatusInternalServerError)
		return
	}

	// Получение файла из формы
	file, handler, err := r.FormFile("myFile") // "myFile" - имя поля в HTML-форме
	if err != nil {
		http.Error(w, "Unable to get file", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Чтение содержимого файла (в переменную data типа []byte)
	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Unable to read file", http.StatusInternalServerError)
		return
	}

	// Проверка на пустой файл
	if len(data) == 0 {
		http.Error(w, "File is empty", http.StatusBadRequest)
		// 400 Bad Request, потому что проблема в запросе клиента (загружен пустой файл), а не в сервере
		return
	}

	// Конвертация через пакет Service
	converted, err := service.ParseAndConv(string(data))
	if err != nil {
		http.Error(w, "Conversion failed", http.StatusInternalServerError)
		return
	}

	// Генерация имени для нового файла
	ext := filepath.Ext(handler.Filename)
	timestamp := time.Now().UTC().Format("2006-01-02_15-04-05")
	newFilename := timestamp + ext

	// Создание и запись в новый файл
	err = os.WriteFile(newFilename, []byte(converted), 0644)
	// 0	специальные флаги (обычно 0)
	// 6	владелец файла (я)		чтение (4) + запись (2) = 6
	// 4	группа пользователей	только чтение (4)
	// 4	остальные пользователи	только чтение (4)
	if err != nil {
		http.Error(w, "Unable to save file", http.StatusInternalServerError)
		return
	}

	// Формирование и отправка ответа
	response := map[string]string{
		"исходный текст":   string(data),
		"результат":        converted,
		"сохранено в файл": newFilename,
	}

	resp, err := json.Marshal(response)
	if err != nil {
		http.Error(w, "Failed to create JSON response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(resp)
}
