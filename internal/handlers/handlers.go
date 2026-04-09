package handlers

import (
	"os"
	"io"
	"net/http"
    "time"
    "path/filepath"

    "github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func IndexHandler(res http.ResponseWriter, req *http.Request) {
	file, err := os.Open("index.html")
	if err != nil {
        http.Error(res, "Файл не найден", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
        http.Error(res, "ошибка при чтении файла", http.StatusInternalServerError)
		return
	}
	res.Write(data)
}


func UploadHandler(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
        http.Error(res, "Метод не поддерживается", http.StatusInternalServerError)
        return
    }

    if err := req.ParseMultipartForm(10 << 20); err != nil {
        http.Error(res, "Файл слишком большой", http.StatusInternalServerError)
        return
    }

    file, handler, err := req.FormFile("myFile")
    if err != nil {
        http.Error(res, "Ошибка получения файла", http.StatusInternalServerError)
        return
    }
    defer file.Close()

    data, err := io.ReadAll(file)
    if err != nil {
        http.Error(res, "Ошибка при чтении данных", http.StatusInternalServerError)
        return
    }

    text := service.MorseConvert(string(data))

    err = os.MkdirAll("uploads", 0755)
    if err != nil {
        http.Error(res, "ошибка", http.StatusInternalServerError)
        return
    }

    root, err := os.OpenRoot("uploads")
    if err != nil {
        http.Error(res, "Ошибка доступа к хранилищу", http.StatusInternalServerError)
        return
    }
    defer root.Close()

    timestamp := time.Now().Format("20060102-150405")
    ext := filepath.Ext(handler.Filename)
    newFileName := timestamp + ext

    dst, err := root.Create(newFileName)
    if err != nil {
        http.Error(res, "Ошибка при создании файла результата", http.StatusInternalServerError)
        return
    }
    defer dst.Close()

    _, err = dst.WriteString(text)
    if err != nil {
        http.Error(res, "Ошибка при записи локального файла", http.StatusInternalServerError)
        return
    }

    res.Header().Set("Content-Type", "text/plain; charset=utf-8")
    res.Write([]byte(text))
}
 
