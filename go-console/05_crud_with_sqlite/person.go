package main

type Person struct {
	Id        int    `db:"id"`
	FirstName string `db:"firstname"`
	LastName  string `db:"lastname"`
}
