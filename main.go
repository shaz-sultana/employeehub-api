package main
import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	_ "github.com/mattn/go-sqlite3"
)

type Employee struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Role   string `json:"role"`
	Salary int    `json:"salary"`
}

var db *sql.DB

func main() {
	var err error
	db, err = sql.Open("sqlite3", "./employees.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	createTable()

	http.HandleFunc("/", rootHandler)
	http.HandleFunc("/employees", employeesHandler)
	http.HandleFunc("/employee", employeeHandler)

	fmt.Println("🚀 Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// Root welcome page
func rootHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to Go Employee API! Use /employees or /employee?id=1")
}

// Create table if not exists
func createTable() {
	query := `CREATE TABLE IF NOT EXISTS employees(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT,
		role TEXT,
		salary INTEGER
	);`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}

// Handle /employees - GET all, POST new
func employeesHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		rows, _ := db.Query("SELECT id, name, role, salary FROM employees")
		defer rows.Close()

		var emps []Employee
		for rows.Next() {
			var e Employee
			rows.Scan(&e.ID, &e.Name, &e.Role, &e.Salary)
			emps = append(emps, e)
		}
		json.NewEncoder(w).Encode(emps)

	case "POST":
		var e Employee
		json.NewDecoder(r.Body).Decode(&e)
		stmt, _ := db.Prepare("INSERT INTO employees(name, role, salary) VALUES(?,?,?)")
		res, _ := stmt.Exec(e.Name, e.Role, e.Salary)
		id, _ := res.LastInsertId()
		e.ID = int(id)
		json.NewEncoder(w).Encode(e)
	}
}

// Handle /employee?id=1 - GET, PUT, DELETE
func employeeHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)

	switch r.Method {
	case "GET":
		var e Employee
		err := db.QueryRow("SELECT id, name, role, salary FROM employees WHERE id=?", id).Scan(&e.ID, &e.Name, &e.Role, &e.Salary)
		if err != nil {
			http.Error(w, "Employee not found", 404)
			return
		}
		json.NewEncoder(w).Encode(e)

	case "PUT":
		var e Employee
		json.NewDecoder(r.Body).Decode(&e)
		_, err := db.Exec("UPDATE employees SET name=?, role=?, salary=? WHERE id=?", e.Name, e.Role, e.Salary, id)
		if err != nil {
			http.Error(w, "Update failed", 500)
			return
		}
		e.ID = id
		json.NewEncoder(w).Encode(e)

	case "DELETE":
		_, err := db.Exec("DELETE FROM employees WHERE id=?", id)
		if err != nil {
			http.Error(w, "Delete failed", 500)
			return
		}
		fmt.Fprintf(w, "Employee %d deleted", id)
	}
}
