package db

import (
	"database/sql"
	"os"

	_ "modernc.org/sqlite"
)

// константа с SQL командами для создания таблицы и индекса по колонке date
const schema = `CREATE TABLE scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT "",
	title VARCHAR(512) NOT NULL DEFAULT "",
	comment TEXT NOT NULL DEFAULT "",
	repeat VARCHAR(128) NOT NULL DEFAULT ""
);
CREATE INDEX event_date ON scheduler (date);
`

var db *sql.DB

func Init(dbFile string) error {
	// проверка наличия файла БД, *создание (файл создаёт SQLite)
	var install bool
	_, err := os.Stat(dbFile)
	if err != nil {
		install = true
	}
	// подключение к БД
	// если install равен true, после открытия БД требуется выполнить
	// sql-запрос с CREATE TABLE и CREATE INDEX
	// если БД новая (install=true), создаётся структура
	db, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}
	if install == true {
		_, err := db.Exec(schema)
		if err != nil {
			return err
		}
	}
	return nil
}

func Close() error {
	if db == nil {
		return nil
	}

	err := db.Close()
	if err != nil {
		return err
	}

	return nil
}
