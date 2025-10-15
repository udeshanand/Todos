package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"time"
	"todo/helper"
)

func listhandler(w http.ResponseWriter, r *http.Request) {
	log.Println("list clicked")

	todos := helper.ViewTable()

	// JSON client
	if r.Header.Get("Content-Type") == "application/json" || r.Header.Get("Accept") == "application/json" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(todos)
		return
	}

	// HTML client
	temp, er := template.ParseFiles("static/list.html")
	if er != nil {
		log.Println("error", er)
	}
	temp.Execute(w, todos)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("home clicked")
	tmpl, _ := template.ParseFiles("static/home.html")
	tmpl.Execute(w, nil)
}

func addhandler(w http.ResponseWriter, r *http.Request) {
	log.Println("add clicked", r.Method)

	if r.Method == http.MethodGet {
		temp, _ := template.ParseFiles("static/add.html")
		temp.Execute(w, nil)
		return
	}

	if r.Method == http.MethodPost {
		var title, desc string

		// 1. Try form first
		title = r.FormValue("title")
		desc = r.FormValue("description")

		// 2. Try JSON if empty
		if title == "" && desc == "" {
			var data struct {
				Title       string `json:"title"`
				Description string `json:"description"`
			}
			if err := json.NewDecoder(r.Body).Decode(&data); err == nil {
				title = data.Title
				desc = data.Description
			}
		}

		log.Printf("Adding Todo -> title=%s, desc=%s\n", title, desc)

		if err := helper.AddToTable(title, desc); err != nil {
			http.Error(w, "Failed to add", http.StatusInternalServerError)
			return
		}

		if r.Header.Get("Content-Type") == "application/json" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			fmt.Fprintf(w, `{"message":"Todo added successfully"}`)
		} else {
			http.Redirect(w, r, "/", http.StatusSeeOther)
		}
	}
}

func updatehandler(w http.ResponseWriter, r *http.Request) {
	log.Println("update clicked", r.Method)

	if r.Method == http.MethodGet {
		idStr := r.URL.Query().Get("id")
		id, _ := strconv.Atoi(idStr)
		todos := helper.ViewTable()
		var todoToEdit helper.Todo
		for _, t := range todos {
			if t.Id == id {
				todoToEdit = t
				break
			}
		}
		tmpl, _ := template.ParseFiles("static/update.html")
		tmpl.Execute(w, todoToEdit)
		return
	}

	if r.Method == http.MethodPost {
		var id int
		var title, desc string
		var completed bool

		// Form
		if r.FormValue("id") != "" {
			id, _ = strconv.Atoi(r.FormValue("id"))
			title = r.FormValue("title")
			desc = r.FormValue("description")
			completed = r.FormValue("completed") == "on"
		} else {
			// JSON
			var data struct {
				ID        int    `json:"id"`
				Title     string `json:"title"`
				Desc      string `json:"description"`
				Completed bool   `json:"completed"`
			}
			if err := json.NewDecoder(r.Body).Decode(&data); err == nil {
				id, title, desc, completed = data.ID, data.Title, data.Desc, data.Completed
			}
		}

		log.Printf("Updating Todo -> id=%d, title=%s, desc=%s, completed=%v\n", id, title, desc, completed)

		helper.UpdateTable(id, title, desc, completed)

		if r.Header.Get("Content-Type") == "application/json" {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"message":"Todo updated successfully"}`)
		} else {
			http.Redirect(w, r, "/list", http.StatusSeeOther)
		}
	}
}

func deletehandler(w http.ResponseWriter, r *http.Request) {
	log.Println("delete clicked", r.Method)

	if r.Method == http.MethodGet {
		temp, _ := template.ParseFiles("static/delete.html")
		temp.Execute(w, nil)
		return
	}

	if r.Method == http.MethodPost {
		var id int

		// Form
		if r.FormValue("id") != "" {
			id, _ = strconv.Atoi(r.FormValue("id"))
		} else {
			// JSON
			var data struct {
				ID int `json:"id"`
			}
			if err := json.NewDecoder(r.Body).Decode(&data); err == nil {
				id = data.ID
			}
		}

		log.Printf("Deleting Todo -> id=%d\n", id)

		helper.DeleteTableRow(id)

		if r.Header.Get("Content-Type") == "application/json" {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"message":"Todo deleted successfully"}`)
		} else {
			http.Redirect(w, r, "/", http.StatusSeeOther)
		}
	}
}

func schedularDelete() {
	tic := time.NewTicker(1 * time.Minute)
	defer tic.Stop()
	for range tic.C {
		helper.DeleteOldTodo()
	}
}

func deleteTablehandler(w http.ResponseWriter, r *http.Request) {
	log.Println("deletetable clicked", r.Method)

	if r.Method == http.MethodGet {
		temp, _ := template.ParseFiles("static/deletetable.html")
		temp.Execute(w, nil)
		helper.DeleteTable()
		return
	}
	if r.Method == http.MethodPost {
		helper.DeleteTable()

		if r.Header.Get("Content-Type") == "application/json" {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"message":"Table deleted successfully"}`)
		} else {
			http.Redirect(w, r, "/", http.StatusSeeOther)
		}
	}
}

func main() {
	defer helper.DB.Close()
	go schedularDelete()
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/list", listhandler)
	http.HandleFunc("/add", addhandler)
	http.HandleFunc("/update", updatehandler)
	http.HandleFunc("/delete", deletehandler)
	http.HandleFunc("/deletetable", deleteTablehandler)

	log.Println("Server running at http://localhost:3000")
	if err := http.ListenAndServe(":3000", nil); err != nil {
		log.Fatal("error", err)
	}
}
