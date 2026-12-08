package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
)

type User struct {
	ID       int
	Name     string
	Email    string
	Password string
}

var userStorage []User
var authenticatedUser *User

func main() {
	fmt.Println("Hi it's a todo list CLI app")
	command := flag.String("command", "no-command", "command to run")
	flag.Parse()

	for {
		runCommand(*command)
		scn := bufio.NewScanner(os.Stdin)
		fmt.Println("enter another command")
		scn.Scan()
		*command = scn.Text()

	}
	fmt.Printf("userStorage: %+v\n", userStorage)
}
		
func runCommand(command string) {
	if command != "register-user" && command != "exit" && authenticatedUser == nil {
		if authenticatedUser == nil {
			loginUser()
		}
	}

	switch command {
	case "create-task":
		createTask()
	case "create-category":
		createCategory()
	case "register-user":
		registerUser()
	case "login":
		loginUser()
	case "exit":
		os.Exit(1)
	default:
		fmt.Println("command is not valid", command)
	}
}

func registerUser() {
	scanner := bufio.NewScanner(os.Stdin)
	var id, name, email, password string

	fmt.Println("Enter your name: ")
	scanner.Scan()
	name = scanner.Text()

	fmt.Println("Enter your email: ")
	scanner.Scan()
	email = scanner.Text()

	id = email

	fmt.Println("Enter your password: ")
	scanner.Scan()
	password = scanner.Text()

	fmt.Println(id, name, email, password)

	user := User{
		ID:       len(userStorage) + 1,
		Name:     name,
		Email:    email,
		Password: password,
	}

	userStorage = append(userStorage, user)
}

func loginUser() {
	scanner := bufio.NewScanner(os.Stdin)
	var email, password string

	fmt.Println("Enter your email: ")
	scanner.Scan()
	email = scanner.Text()

	fmt.Println("Enter your password: ")
	scanner.Scan()
	password = scanner.Text()

	fmt.Println(email, password)

	// check if user exists

	for _, user := range userStorage {
		if user.Email == email && user.Password == password {
			fmt.Println("you're successfully logged in")
			authenticatedUser = &user

			break
		}
	}
	if authenticatedUser == nil {
		fmt.Println("the Email or pass is incorrect")
	}
}

func createTask() {
	fmt.Println("authenticated user.Email ", authenticatedUser.Email)
	scn := bufio.NewScanner(os.Stdin)
	var name, duedate, category string

	fmt.Println("enter the task title")
	scn.Scan()
	name = scn.Text()

	fmt.Println("enter the task category")
	scn.Scan()
	category = scn.Text()

	fmt.Println("enter the task due date")
	scn.Scan()
	duedate = scn.Text()

	fmt.Println("task :", name, duedate, category)

}

func createCategory() {
	scn := bufio.NewScanner(os.Stdin)
	var title, color string

	fmt.Println("enter the category title")
	scn.Scan()
	title = scn.Text()

	fmt.Println("enter the category color")
	scn.Scan()
	color = scn.Text()

	fmt.Println("category", title, color)
}
