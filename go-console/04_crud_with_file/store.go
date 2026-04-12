package main

import (
	"encoding/json"
	"errors"
	"os"
)

const dbFile = "person.json"

func loadAll() ([]Person, error) {
	_, err := os.Stat(dbFile)
	if os.IsNotExist(err) {
		return []Person{}, nil
	}
	content, err := os.ReadFile(dbFile)
	if err != nil {
		return nil, err
	}
	var people []Person
	err = json.Unmarshal(content, &people)
	return people, err
}

func saveAll(persons []Person) error {
	data, err := json.MarshalIndent(persons, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(dbFile, data, 0644)
}

func nextId(persons []Person) int {
	maxId := 0
	for _, p := range persons {
		if p.Id > maxId {
			maxId = p.Id
		}
	}
	return maxId + 1
}

func findById(persons []Person, id int) (Person, int, error) {
	for i, p := range persons {
		if p.Id == id {
			return p, i, nil
		}
	}
	return Person{}, -1, errors.New("person not found")
}
