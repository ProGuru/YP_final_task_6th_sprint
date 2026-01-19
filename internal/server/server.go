//server Здесь вы реализуете функцию, которая создаёт новый сервер, http-роутер и зарегистрирует ваши хендлеры в нём.

/*
В этом пакете вы реализуете функцию для создания http-сервера.
Алгоритм реализации:
Создайте структуру сервера с полями для логгера (log.Logger) и http-сервера (http.Server).
Создайте функцию, в которой нужно создать http-роутер. Функция принимает log.Logger и возвращает экземпляр структуры вашего сервера.
Зарегистрируйте ваши хендлеры в http-роутере.
Создайте экземпляр структуры http.Server. Для настройки вашего сервера используйте следующие поля:

	Addr — используйте порт 8080.
	Handler — передайте ваш http-роутер.
	ErrorLog — передайте ваш логгер.
	ReadTimeout — таймаут для чтения. 5 секунд.
	WriteTimeout — таймаут для записи. 10 секунд.
	IdleTimeout — таймаут ожидания следующего запроса. 15 секунд.

Верните ссылку на ваш сервер.
*/
package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

// 1. Создайте структуру сервера с полями для логгера (log.Logger) и http-сервера (http.Server)
type Server struct {
	Logger *log.Logger
	Server *http.Server
}

// 2. Создайте функцию, в которой нужно создать http-роутер. Функция принимает log.Logger и возвращает экземпляр структуры вашего сервера
func NewServer(logFile *log.Logger) *Server {
	mux := http.NewServeMux()
	// 3. Зарегистрируйте ваши хендлеры в http-роутере
	mux.HandleFunc("/", handlers.HandleReturningHTML)
	mux.HandleFunc("/upload", handlers.HandleConvertFile)

	// 4. Создайте экземпляр структуры http.Server
	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     logFile,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	// 5. Верните ссылку на ваш сервер.
	return &Server{
		Logger: logFile,
		Server: server,
	}
}
