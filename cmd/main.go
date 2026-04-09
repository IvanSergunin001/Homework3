package main

import(
	"log"
	"os"
	
	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	flog, err := os.OpenFile(`server.log`, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
    if err != nil {
        log.Println("текст", err)
    }

	logger := log.New(flog, `serv `, log.LstdFlags|log.Lshortfile)
	server := server.CreateRouter(logger)

	err = server.ListenAndServe()
    if err != nil {
		logger.Fatalf("Ошибка запуска сервера: %v", err)
	}

}
