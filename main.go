package main

import (
	"log"

	"github.com/joho/godotenv"

	"github.com/otuzi/go-final/pkg/db"
	"github.com/otuzi/go-final/pkg/server"
)

func main() {
	// Вся работа вынесена в run, чтобы log.Fatal вызывался уже после
	// выполнения отложенных вызовов: os.Exit внутри Fatal их пропускает.
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run загружает конфигурацию, открывает базу данных и запускает сервер.
func run() error {
	// Переменные из .env подгружаются, если файл есть. Уже заданные в окружении
	// переменные имеют приоритет и файлом не перезаписываются.
	if err := godotenv.Load(); err == nil {
		log.Println("загружены переменные окружения из .env")
	}

	if err := db.Init(db.ConfigFromEnv()); err != nil {
		return err
	}
	defer db.Close()

	return server.Run()
}
