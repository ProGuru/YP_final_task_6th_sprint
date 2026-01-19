package handlers

import (
	"net/http"
	"os"
)

// Для корневого эндпоинта / нужно реализовать хендлер, который возвращает HTML из файла index.html.
func HandleReturningHTML(w http.ResponseWriter, r *http.Request) {
	filePath := "../../index.html"

	data, err := os.ReadFile(filePath)
	if err != nil {
		http.Error(w, "внутренняя ошибка!!!", http.StatusInternalServerError)
	}
	w.Write(data)
}

// Второй хендлер для эндпоинта /upload должен выполнять следующие действия:
func HandleConvertFile(w http.ResponseWriter, r *http.Request) {

}
