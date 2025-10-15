package helper

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

var DB *sql.DB

type Todo struct {
	Id          int
	Title       string
	Description string
	Completed   bool
	Created_at  time.Time
}

func init() {
	er := godotenv.Load()
	if er != nil {
		log.Fatalf("Error loading .env file: %s", er)
	}
	cs := os.Getenv("connectionstring")
	var err error
	DB, err = sql.Open("mysql", cs)
	if err != nil {
		fmt.Println("error while connecting to the database", err)
	}
	_, errs := DB.Exec(`CREATE TABLE IF NOT EXISTS todos (
		id INT AUTO_INCREMENT PRIMARY KEY,
		title VARCHAR(100),
		description TEXT,
		completed BOOLEAN DEFAULT false,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`)
	if errs != nil {
		log.Fatal("Error creating table:", err)
	}

	fmt.Println("Database connected & table ensured successfully")

}

func AddToTable(title string, description string) error {
	_, err := DB.Exec("INSERT INTO todos (title, description) VALUES (?, ?)", title, description)
	if err != nil {
		log.Fatal("Error inserting todo:", err)
	}
	fmt.Println("Todo inserted successfully")
	return nil
}
func UpdateTable(Id int, tils string, desc string, comp bool) error {
	_, err := DB.Exec("UPDATE todos SET title = ?, description = ?, completed = ? WHERE id = ?", tils, desc, comp, Id)
	if err != nil {
		return fmt.Errorf("error updating todo: %v", err)
	}
	fmt.Println("Todo updated successfully")
	return nil
}
func ViewTable() []Todo {
	var Out = make([]Todo, 0, 10)

	rows, err := DB.Query("select * from todos")
	if err != nil {
		fmt.Println("Error while table select operation", err)
		fmt.Println("error", err)
	}
	defer rows.Close()

	for rows.Next() {
		var t Todo
		var createdstr string
		er := rows.Scan(&t.Id, &t.Title, &t.Description, &t.Completed, &createdstr)
		if er != nil {
			fmt.Println("error", er)
		}
		t.Created_at, err = time.Parse("2006-01-02 15:04:05", createdstr)
		if err != nil {
			fmt.Println("Error", err)

		}
		Out = append(Out, t)
	}
	return Out
}
func DeleteTableRow(id int) error {
	_, err := DB.Exec("delete from  todos where id = ?", id)
	if err != nil {
		fmt.Println("Error while table select operation", err)
		return err
	}
	return nil
}
func DeleteTable() error {
	_, err := DB.Exec("drop table if exists todos")
	if err != nil {
		fmt.Println("Error while table select operation", err)
		return err
	}
	return nil
}
func DeleteOldTodo() error {

	_, err := DB.Exec("DELETE FROM todos WHERE created_at < NOW() - INTERVAL 1 minute and id > 0")
	if err != nil {
		fmt.Println("error", err)
		return err
	}
	return nil
}
