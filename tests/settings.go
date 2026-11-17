package tests

import "os"

var Port = 7540
var DBFile = "../scheduler.db"
var FullNextDate = true
var Search = true

// Token — JWT-токен для сервера, запущенного с TODO_PASSWORD. Токен привязан
// к паролю и действует 8 часов, поэтому в файле не хранится, а берётся из
// переменной окружения TODO_TOKEN. Как получить: см. README, раздел
// «Запуск тестов». Если сервер запущен без пароля, переменная не нужна.
var Token = os.Getenv("TODO_TOKEN")
