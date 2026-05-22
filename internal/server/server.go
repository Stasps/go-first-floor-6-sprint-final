// Package server предоставляет функционал для создания и настройки HTTP-сервера.
//
// Пакет содержит структуру Server, объединяющую логгер и HTTP-сервер,
// а также функцию NewServer для инициализации сервера с предварительно
// настроенными хендлерами и таймаутами.
package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

// Server представляет экземпляр HTTP-сервера с логгером.
//
// Поля:
//   - Logger — логгер для записи ошибок сервера.
//   - HTTPServer — настроенный HTTP-сервер с роутером и таймаутами.
type Server struct {
	Logger     *log.Logger
	HTTPServer *http.Server
}

// NewServer создаёт и настраивает новый экземпляр HTTP-сервера.
//
// Параметры:
//   - logger — логгер, используемый для записи ошибок сервера.
//
// Возвращает указатель на структуру Server с настроенным HTTPServer.
//
// Настройки сервера:
//   - Адрес: :8080
//   - Роутер: стандартный http.ServeMux
//   - Хендлеры:
//     GET  /      — возвращает HTML-форму (handlers.GetIndex)
//     POST /upload — обрабатывает загрузку файла (handlers.UploadFile)
//   - ErrorLog: переданный логгер
//   - Таймауты:
//     ReadTimeout:  5 секунд
//     WriteTimeout: 10 секунд
//     IdleTimeout:  15 секунд
func NewServer(logger *log.Logger) *Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handlers.GetIndex)
	mux.HandleFunc("/upload", handlers.UploadFile)

	return &Server{
		Logger: logger,
		HTTPServer: &http.Server{
			Addr:         ":8080",
			Handler:      mux,
			ErrorLog:     logger,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  15 * time.Second,
		},
	}
}
