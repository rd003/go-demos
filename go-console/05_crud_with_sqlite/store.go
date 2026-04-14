package main

import (
	"errors"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

const dbFile = "persons.db"

var db *sqlx.DB

func initDb() error {
	var err error
	db, err = sqlx.Open("sqlite", dbFile)
	if err != nil {
		return err
	}

	_, err = db.Exec(`
 CREATE TABLE IF NOT EXISTS persons (
			id        INTEGER PRIMARY KEY AUTOINCREMENT,
			firstname TEXT NOT NULL,
			lastname  TEXT NOT NULL
		)
   `)
	return err
}

func loadAll() ([]Person, error) {
	var persons []Person
	err := db.Select(&persons, "SELECT id, firstname, lastname FROM persons")
	return persons, err
}

func createRecord(p *Person) error {
	result, err := db.Exec("INSERT INTO persons (firstname, lastname) VALUES (?, ?)", p.FirstName, p.LastName)

	if err != nil {
		return err
	}

	id, _ := result.LastInsertId()
	p.Id = int(id)
	return nil
}

func updateRecord(p Person) error {
	result, err := db.Exec("UPDATE persons SET firstname = ?, lastname = ? WHERE id = ?",
		p.FirstName, p.LastName, p.Id)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()

	if rows == 0 {
		return errors.New("person not found")
	}
	return nil
}

func findById(id int) (Person, error) {
	var p Person
	err := db.Get(&p, "SELECT id, firstname, lastname FROM persons WHERE id = ?", id)
	if err != nil {
		return Person{}, errors.New("Person not found")
	}
	return p, nil
}

func deleteRecord(id int) error {
	result, err := db.Exec("DELETE FROM persons WHERE id = ?", id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()

	if rows == 0 {
		return errors.New("person not found")
	}
	return nil
}

func closeDb() {
	if db != nil {
		db.Close()
	}
}
