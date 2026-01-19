package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	// 1. Здесь, в функции main() нужно создать логгер,
	logFile, err := os.OpenFile("info.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0755)
	if err != nil {
		log.Fatal(err)
	}
	defer logFile.Close()
	log.SetOutput(logFile)                               // устанавливаем назначение вывода в файл info.log
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile) // добавляем флаги для вывода даты, времени, имени файла
	mylog := log.New(logFile, `serv `, log.LstdFlags|log.Lshortfile)

	// 2. Далее создать сервер с помощью вашей функции из пакета server, и запустить его.
	myServer := server.NewServer(mylog)
	err = myServer.Server.ListenAndServe()

	// 3. Если при запуске сервера возникают ошибки, выведите её с помощью логгера на уровне Fatal.
	if err != nil {
		log.Fatal(err)
	}
}
