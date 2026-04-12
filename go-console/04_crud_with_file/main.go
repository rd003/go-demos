package main

import "fmt"

func main() {
	for {
		fmt.Println("\n--- Person Manager ---")
		fmt.Println("1. Create entry")
		fmt.Println("2. Update entry")
		fmt.Println("3. Read all")
		fmt.Println("4. Read one")
		fmt.Println("5. Delete")
		fmt.Println("6. Exit")
		fmt.Print("Select option: ")

		var choice int
		fmt.Scan(&choice)

		switch choice {
		case 1:
			createPerson()
		case 2:
			UpdatePerson()
		case 3:
			readAll()
		case 4:
			readOne()
		case 5:
			deleteOne()
		case 6:
			fmt.Println("Exiting...")
			return
		default:
			fmt.Println("Invalid options")
		}

	}
}

func createPerson() {
	persons, err := loadAll()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	var p Person
	p.Id = nextId(persons)
	fmt.Print("Enter fist name: ")
	fmt.Scan(&p.FirstName)
	fmt.Print("Enter last name: ")
	fmt.Scan(&p.LastName)

	persons = append(persons, p)

	if err := saveAll(persons); err != nil {
		fmt.Println("Error on saving data: ", err)
		return
	}
	fmt.Printf("Person is created with id: %d\n", p.Id)
}

func UpdatePerson() {
	persons, err := loadAll()
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	var id int
	fmt.Print("Enter id of a person you want to edit: ")
	fmt.Scan(&id)

	_, index, err := findById(persons, id)

	fmt.Print("FirstName: ")
	fmt.Scan(&persons[index].FirstName)

	fmt.Print("LastName: ")
	fmt.Scan(&persons[index].LastName)

	if err := saveAll(persons); err != nil {
		fmt.Print("Error on saving: ", err)
		return
	}

	fmt.Println("Record is updated")
}

func readAll() {
	persons, err := loadAll()
	if err != nil {
		fmt.Println("error: ", err)
		return
	}

	if len(persons) == 0 {
		fmt.Println("No records found.")
		return
	}

	fmt.Println("\nID  | First Name       | Last Name")
	fmt.Println("----|------------------|------------------")

	for _, p := range persons {
		fmt.Printf("%-4d| %-17s| %s\n", p.Id, p.FirstName, p.LastName)
	}
}

func readOne() {
	persons, err := loadAll()
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	var id int
	fmt.Print("Enter id: ")
	fmt.Scan(&id)

	p, _, err := findById(persons, id)
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}
	fmt.Printf("\nID: %d | First Name: %s | Last Name: %s\n", p.Id, p.FirstName, p.LastName)
}

func deleteOne() {
	persons, err := loadAll()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	var id int
	fmt.Print("Enter id: ")
	fmt.Scan(&id)

	_, index, err := findById(persons, id)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	persons = append(persons[:index], persons[index+1:]...)

	if err := saveAll(persons); err != nil {
		fmt.Println("Error: ", err)
		return
	}

	fmt.Println("Person deleted successfully.")
}
