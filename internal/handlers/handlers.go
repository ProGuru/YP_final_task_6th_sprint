package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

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
/*
Парсить html-форму из файла index.html.
Получить файл из формы (не забудьте его закрыть).
Прочитать данные из файла.
Передать эти данные в функцию автоопределения из пакета service, которую вы создали, чтобы получить переконвертируемую строку.
Создать локальный файл. Эта операция обычно небезопасна и так делать не рекомендуется, но в рамках нашего задания хотелось бы более наглядного результата, поэтому мы решились на этот шаг, ради видимого результата. А вообще, обычно используют временные файлы.
Записать в локальный файл результат конвертации строки. Для генерации имени файла вы можете использовать время с помощью time.Now().UTC().String(). Чтобы получить расширения файла, используйте filepath.Ext().
Вернуть результат конвертации строки.
*/
func HandleConvertFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "принимаются только POST запросы", http.StatusMethodNotAllowed)
		return
	}
	// разбор данных формы
	r.ParseMultipartForm(10 << 20) // 10 MB

	// получаем файл из формы
	file, _, err := r.FormFile("myFile") // возвращает файл с указанным ключом
	if err != nil {
		http.Error(w, "ошибка при получении файла", http.StatusInternalServerError)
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

	// считываем информацию из нового файла в буфер
	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "ошибка при считывании информации из файла", http.StatusInternalServerError)
		return
	}

	// создаём текстовый файл
	fileDownloadedName := "Morse.txt"
	dst, err := root.Create(fileDownloadedName)
	if err != nil {
		http.Error(w, "ошибка создании файла", http.StatusInternalServerError)
		return
	}

	// конвертируем строку
	converterText, err := service.MorseConvert(string(data))
	if err != nil {
		http.Error(w, "ошибка при конвертации файла", http.StatusInternalServerError)
		return
	}

	// записываем в созданный файл результат конвертации
	_, err = dst.WriteString(converterText)
	if err != nil {
		http.Error(w, "ошибка при записи конвертированного значения в файл", http.StatusInternalServerError)
		return
	}

	// устанавливаем заголовки для скачивания
	fileStat, err := dst.Stat()
	if err != nil {
		http.Error(w, "внутренняя ошибка", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Disposition", "attachment; filename="+fileDownloadedName)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Length", fmt.Sprint(fileStat.Size()))

	_, err = w.Write([]byte(converterText))
	if err != nil {
		http.Error(w, "не удалось записать текст в тело ответа", http.StatusInternalServerError)
		return
	}
}
