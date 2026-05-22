// Программа запускает HTTP-сервер для конвертации текста в азбуку Морзе и обратно.
//
// Сервер предоставляет веб-интерфейс (HTML-страницу) для загрузки файлов.
// Загруженный файл может содержать обычный текст или код Морзе.
// Результат конвертации сохраняется в новый файл и возвращается пользователю.
//
// Запуск:
// go run cmd/main.go
//
// После запуска сервер доступен по адресу: http://localhost:8080
package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	// создаём логгер
	logger := log.New(os.Stderr, "server: ", log.LstdFlags) // дата + время
	logger.Println("Сервер запущен")

	// создаём сервер
	srv := server.NewServer(logger)

	// запускаем сервер
	if err := srv.HTTPServer.ListenAndServe(); err != nil {
		logger.Fatal(err)
	}

}
