package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

func main() {
	// Подключаемся к БД
	connStr := "postgres://postgres:postgres@localhost:5432/linkmefu?sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Проверяем соединение
	if err := db.Ping(); err != nil {
		log.Fatal("Database not available:", err)
	}

	// Читаем SQL файл миграции
	migrationSQL, err := os.ReadFile("migrations/001_init_schema.up.sql")
	if err != nil {
		log.Fatal("Failed to read migration file:", err)
	}

	// Выполняем миграцию
	_, err = db.Exec(string(migrationSQL))
	if err != nil {
		log.Fatal("Migration failed:", err)
	}

	fmt.Println("✅ Migration completed successfully!")
}
