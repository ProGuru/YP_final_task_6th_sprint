package handlers

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// Для корневого эндпоинта / нужно реализовать хендлер, который возвращает HTML из файла index.html.
func HandleReturningHTML(w http.ResponseWriter, r *http.Request) {
	// корневая директория находится в верхнем каталоге проекта, то есть она не там где лежит main, поэтому директорию менять не нужно
	baseDir, err := os.Getwd()
	dwnFile := filepath.Join(baseDir, "index.html")

	root, err := os.OpenRoot(baseDir) // ограничиваем файловую систему указанной директорией и не позволяем выходить за её пределы
	if err != nil {
		http.Error(w, "внутренняя ошибка", http.StatusInternalServerError)
		return
	}
	defer root.Close()

	// открываем файл
	dwnFile = filepath.Base(dwnFile) // возвращаем имя файла
	file, err := root.Open(dwnFile)
	if err != nil {
		http.Error(w, fmt.Sprintf("файл %s из директории %s не найден", dwnFile, baseDir), http.StatusNotFound)
		return
	}
	defer file.Close()

	// устанавливаем заголовки для скачивания
	w.Header().Set("Content-Disposition", "attachment; filename="+dwnFile)
	// можно указать нужный тип файла
	w.Header().Set("Content-Type", "text/html")
	fileStat, err := file.Stat()
	if err != nil {
		http.Error(w, "внутренняя ошибка", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Length", fmt.Sprint(fileStat.Size()))

	// копируем содержимое файла в ответ
	_, err = io.Copy(w, file)
	if err != nil {
		http.Error(w, "ошибка при отправке файла", http.StatusInternalServerError)
		return
	}
}

// Второй хендлер для эндпоинта /upload должен выполнять следующие действия:
func HandleConvertFile(w http.ResponseWriter, r *http.Request) {
	// разбор данных формы
	r.ParseMultipartForm(10 << 20) // 10 MB

	// получаем файл из формы
	file, _, err := r.FormFile("myFile") // возвращает файл с указанным ключом
	if err != nil {
		http.Error(w, "ошибка при получении файла", http.StatusBadRequest)
		return
	}
	// закрываем файл
	defer file.Close()

	// ограничиваем файловую систему указанной директорией и не позволяем выходить за её пределы
	baseDir, err := os.Getwd()
	root, err := os.OpenRoot(baseDir)
	if err != nil {
		http.Error(w, "внутренняя ошибка", http.StatusInternalServerError)
		return
	}
	defer root.Close()

	// создаём файл с конвертированным значением
	fileDownloadedName := time.Now().UTC().String() + ".txt"
	dst, err := root.Create(fileDownloadedName)
	if err != nil {
		http.Error(w, "ошибка при создании файла", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	// копируем содержимое загруженного файла в новый файл
	_, err = io.Copy(dst, file)
	if err != nil {
		http.Error(w, "ошибка при записи файла", http.StatusInternalServerError)
		return
	}

	// считываем информацию из нового файла в буфер
	data, err := os.ReadFile(fileDownloadedName)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		http.Error(w, "ошибка при считывании информации из файла", http.StatusInternalServerError)
		return
	}

	// записываем в созданный файл результат конвертации
	dst, err = root.Create(fileDownloadedName) // удаляем содержимое файла
	if err != nil {
		http.Error(w, "ошибка при очистке содержимого файла", http.StatusInternalServerError)
		return
	}
	converterText, err := service.MorseConvert(string(data))
	if err != nil {
		http.Error(w, "ошибка при конвертации файла", http.StatusInternalServerError)
		return
	}
	_, err = dst.WriteString(converterText)
	if err != nil {
		http.Error(w, "ошибка при записи конвертированного значения в файл", http.StatusInternalServerError)
		return
	}

	// устанавливаем заголовки для скачивания
	w.Header().Set("Content-Disposition", "attachment; filename="+fileDownloadedName)
	// можно указать нужный тип файла
	w.Header().Set("Content-Type", "text/html")
	fileStat, err := dst.Stat()
	if err != nil {
		http.Error(w, "внутренняя ошибка", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Length", fmt.Sprint(fileStat.Size()))

	// копируем содержимое файла в ответ
	_, err = io.Copy(w, dst)
	if err != nil {
		http.Error(w, "ошибка при отправке файла", http.StatusInternalServerError)
		return
	}
}
