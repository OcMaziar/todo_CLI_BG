package main

import (
	"bufio"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type User struct {
	ID       int
	Name     string
	Email    string
	Password string
}

func (u *User) print() {
	fmt.Println("User :", u.ID, u.Name, u.Email)
}

type Task struct {
	ID         int
	Title      string
	DueDate    string
	CategoryID int
	IsDone     bool
	UserID     uint
}

type Category struct {
	ID     int
	Title  string
	Color  string
	UserID int
}

var (
	userStorage     []User
	taskStorage     []Task
	categoryStorage []Category

	authenticatedUser *User

	serializationMode string
)

const (
	userStoragePath = "user.txt"

	ManDaravardiSerializationMode = "manDaravardi"
	JsonSerializationMode         = "json"
)

func main() {

	//Load userStorage from file

	fmt.Println("Hi it's a todo list CLI app")
	modeFlag := flag.String("serialize-mode", ManDaravardiSerializationMode, "serialization mode to write data on file")
	command := flag.String("command", "no-command", "command to run")
	flag.Parse()

	loadUserStorageFromFile(*modeFlag)

	switch *modeFlag {

	case ManDaravardiSerializationMode:
		serializationMode = ManDaravardiSerializationMode
	default:
		serializationMode = JsonSerializationMode

	}

	for {
		runCommand(*command)
		scn := bufio.NewScanner(os.Stdin)
		fmt.Println("enter another command")
		scn.Scan()
		*command = scn.Text()

	}

}

func runCommand(command string) {
	if command != "register-user" && command != "exit" && command != "login" && authenticatedUser == nil {

		loginUser()
		if authenticatedUser == nil {
			return
		}

	}

	switch command {
	case "create-task":
		createTask()
	case "create-category":
		createCategory()
	case "register-user":
		registerUser()
	case "list-task":
		ListTask()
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
		Password: hashThePassword(password),
	}

	userStorage = append(userStorage, user)
	writeUserToFile(user)

	//save user data in user.txt file
	//create user.txt file
	//write user record in the user.txt file

}

func ListTask() {
	for _, task := range taskStorage {
		if authenticatedUser.ID == int(task.UserID) {
			fmt.Println(task)
		}
	}
}

func loginUser() {
	fmt.Println("login process")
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

	for i, user := range userStorage {
		if user.Email == email && user.Password == hashThePassword(password) {
			authenticatedUser = &userStorage[i]
			fmt.Println("you're successfully logged in")
			return

		}
	}
	if authenticatedUser == nil {
		fmt.Println("the Email or pass is incorrect")
	}
}

func createTask() {

	scn := bufio.NewScanner(os.Stdin)
	var Title, duedate, category string

	fmt.Println("enter the task title")
	scn.Scan()
	Title = scn.Text()

	fmt.Println("enter the categoryID")
	scn.Scan()
	category = scn.Text()

	categoryID, err := strconv.Atoi(category) // convert category as string to integer

	if err != nil {
		fmt.Printf("invalid category ID, %v", err)

		return
		//reflect
	}

	isFound := false
	for _, c := range categoryStorage {
		if c.ID == categoryID && c.UserID == authenticatedUser.ID {
			isFound = true
			break
		}
	}

	if !isFound {
		fmt.Println("category not found or not owned by the user")
		return
	}

	fmt.Println("enter the task due date")
	scn.Scan()
	duedate = scn.Text()

	fmt.Println("task :", Title, duedate, category)

	if authenticatedUser != nil {

		task := Task{
			ID:         len(taskStorage) + 1,
			Title:      Title,
			DueDate:    duedate,
			CategoryID: categoryID,
			IsDone:     false,
			UserID:     uint(authenticatedUser.ID),
		}
		taskStorage = append(taskStorage, task)
	}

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

	category := Category{
		ID:     len(categoryStorage) + 1,
		Title:  title,
		Color:  color,
		UserID: authenticatedUser.ID,
	}
	categoryStorage = append(categoryStorage, category)
}

func loadUserStorageFromFile(serializationMode string) {
	file, err := os.Open(userStoragePath)
	if err != nil {
		fmt.Println("cant open the file", err)
	}
	defer file.Close()

	var data = make([]byte, 1024)

	n, oErr := file.Read(data)

	if oErr != nil {
		fmt.Println("cant read from the file", oErr)
	}

	var dataStr = string(data[:n])
	// dataStr = strings.Trim(dataStr, "\n")

	userSlice := strings.Split(dataStr, "\n")
	fmt.Println("len userSlice", len(userSlice), serializationMode)

	for _, userStr := range userSlice {
		if strings.TrimSpace(userStr) == "" {

			continue
		}
		var userStruct = User{}
		switch serializationMode {
		// do nothing, already handled below
		case ManDaravardiSerializationMode:
			fmt.Println("mandar", userStr)

			var dErr error
			userStruct, dErr = deserializedFromManDaravardi(userStr)
			if dErr != nil {
				fmt.Println("cant deserialized user record to user struct", dErr)
				return
			}

		case JsonSerializationMode:
			if userStr[0] != '{' && userStr[len(userStr)-1] != '}' {
				continue
			}
			fmt.Println("json", userStr)
			// Implement JSON deserialization if needed
			uErr := json.Unmarshal([]byte(userStr), &userStruct)
			if uErr != nil {
				fmt.Println("cant deserialized user record to user struct", uErr)
				return
			}
		default:
			fmt.Println("invalid serialization mode")
			return

		}

		fmt.Println("unmarshaled user struct", userStruct)
		userStorage = append(userStorage, userStruct)
	}

}

func writeUserToFile(user User) {
	var file *os.File

	file, err := os.OpenFile(userStoragePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0777)
	if err != nil {
		fmt.Println("can't create or open file", err)

		return
	}
	defer file.Close()

	var data []byte
	//serialize user data and write to file  struct / object
	if serializationMode == ManDaravardiSerializationMode {

		data = []byte(fmt.Sprintf("id : %d, name : %s, email : %s, password : %s\n",
			user.ID, user.Name, user.Email, user.Password))

	} else if serializationMode == JsonSerializationMode {
		// Implement JSON serialization if needed

		var jErr error
		data, jErr = json.Marshal(user)
		if jErr != nil {
			fmt.Println("error serializing user to JSON:", jErr)
			return
		}

		data = append(data, []byte("\n")...) // Add newline for separation

	} else {
		fmt.Println("unsupported serialization mode")
		return
	}

	numberOfWrittenBytes, wErr := file.Write(data)
	if wErr != nil {
		fmt.Println("can't write on the file", wErr)
		return
	}

	fmt.Println("numberOfWrittenBytes: ", numberOfWrittenBytes)

	file.Close()

}

func deserializedFromManDaravardi(userStr string) (User, error) {

	userFields := strings.Split(userStr, ",")
	var user = User{}
	for _, field := range userFields {
		values := strings.Split(field, ": ")
		if len(values) != 2 {
			fmt.Println("record is not valid", len(values))

			continue
		}
		fieldName := strings.ReplaceAll(values[0], " ", "")
		fieldValue := values[1]
		//fieldValue := strings.TrimSpace(values[1])

		switch fieldName {
		case "id":
			id, err := strconv.Atoi(fieldValue)
			if err != nil {
				fmt.Println("invalid id value", err)
				return User{}, fmt.Errorf("str conv error")
			}
			user.ID = id
		case "name":
			user.Name = fieldValue
		case "email":
			user.Email = fieldValue
		case "password":
			user.Password = fieldValue
		}
	}
	// fmt.Println("data", data)
	fmt.Printf("user: %+v\n", user)
	return user, nil
}

func hashThePassword(password string) string {
	hash := md5.Sum([]byte(password))
	return hex.EncodeToString(hash[:])
}
