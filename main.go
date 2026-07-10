package main
package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type Material struct {
	ID       int
	Name     string
	Quantity int
	Unit     string
	Status   string
	Date     string
}

type Worker struct {
	ID       int
	Name     string
	Role     string
	Status   string
	CheckIn  string
	CheckOut string
	Date     string
}

type AttendanceRecord struct {
	ID       int
	WorkerID int
	Name     string
	Date     string
	CheckIn  string
	CheckOut string
	Status   string
}

var db *sql.DB

func init() {
	var err error
	// Buat DSN (Data Source Name) dari config
	var dsn string
	if DB_PASSWORD == "" {
		dsn = fmt.Sprintf("%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True",
			DB_USER, DB_HOST, DB_PORT, DB_NAME)
	} else {
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True",
			DB_USER, DB_PASSWORD, DB_HOST, DB_PORT, DB_NAME)
	}

	db, err = sql.Open("mysql", dsn)
	if err != nil {
		panic("Error membuka koneksi MySQL: " + err.Error())
	}

	// Test koneksi
	if err := db.Ping(); err != nil {
		panic("Gagal terhubung ke database: " + err.Error())
	}

	fmt.Println("✓ Terhubung ke database MySQL: " + DB_NAME)

	createDatabase()
	createTables()
}

func createDatabase() {
	// Buat database jika belum ada
	var dsn string
	if DB_PASSWORD == "" {
		dsn = fmt.Sprintf("%s@tcp(%s:%s)/",
			DB_USER, DB_HOST, DB_PORT)
	} else {
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/",
			DB_USER, DB_PASSWORD, DB_HOST, DB_PORT)
	}

	dbCreate, err := sql.Open("mysql", dsn)
	if err != nil {
		panic(err)
	}
	defer dbCreate.Close()

	_, err = dbCreate.Exec("CREATE DATABASE IF NOT EXISTS " + DB_NAME + " CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci")
	if err != nil {
		panic("Gagal membuat database: " + err.Error())
	}
}

func createTables() {
	materialsTable := `
	CREATE TABLE IF NOT EXISTS materials (
		id INT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		quantity INT NOT NULL,
		unit VARCHAR(50) NOT NULL,
		status VARCHAR(50) DEFAULT 'Belum Dipesan',
		date DATETIME NOT NULL
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
	`

	workersTable := `
	CREATE TABLE IF NOT EXISTS workers (
		id INT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		role VARCHAR(100) NOT NULL,
		status VARCHAR(50) DEFAULT 'Aktif',
		date DATETIME NOT NULL
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
	`

	attendanceTable := `
	CREATE TABLE IF NOT EXISTS attendance (
		id INT AUTO_INCREMENT PRIMARY KEY,
		worker_id INT NOT NULL,
		date DATE NOT NULL,
		check_in TIME,
		check_out TIME,
		status VARCHAR(50) DEFAULT 'Belum Absen',
		FOREIGN KEY(worker_id) REFERENCES workers(id) ON DELETE CASCADE,
		INDEX idx_worker_date (worker_id, date)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
	`

	db.Exec(materialsTable)
	db.Exec(workersTable)
	db.Exec(attendanceTable)
}

func main() {
	defer db.Close()

	// Static files
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Routes
	http.HandleFunc("/", home)
	http.HandleFunc("/materials", materialsPage)
	http.HandleFunc("/add-material", addMaterial)
	http.HandleFunc("/delete-material", deleteMaterial)
	http.HandleFunc("/update-material", updateMaterial)

	http.HandleFunc("/workers", workersPage)
	http.HandleFunc("/add-worker", addWorker)
	http.HandleFunc("/delete-worker", deleteWorker)

	http.HandleFunc("/attendance", attendancePage)
	http.HandleFunc("/check-in", checkIn)
	http.HandleFunc("/check-out", checkOut)
	http.HandleFunc("/attendance-history", attendanceHistory)

	separator := "=================================================="
	fmt.Println("\n" + separator)
	fmt.Println("🏗️  CONSTRUCTION PROJECT MANAGEMENT SYSTEM")
	fmt.Println(separator)
	fmt.Println("✓ Database: MySQL (" + DB_NAME + ")")
	fmt.Println("✓ Server berjalan di: http://localhost:8080")
	fmt.Println(separator + "\n")
	http.ListenAndServe(":8080", nil)
}

func home(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("templates/index.html"))
	tmpl.Execute(w, nil)
}

// ============== MATERIALS HANDLERS ==============

func materialsPage(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, name, quantity, unit, status, date FROM materials ORDER BY date DESC")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var materials []Material
	for rows.Next() {
		var m Material
		if err := rows.Scan(&m.ID, &m.Name, &m.Quantity, &m.Unit, &m.Status, &m.Date); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		materials = append(materials, m)
	}

	tmpl := template.Must(template.ParseFiles("templates/materials.html"))
	tmpl.Execute(w, materials)
}

func addMaterial(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		name := r.FormValue("name")
		quantity, _ := strconv.Atoi(r.FormValue("quantity"))
		unit := r.FormValue("unit")
		status := r.FormValue("status")
		date := time.Now().Format("2006-01-02 15:04:05")

		_, err := db.Exec("INSERT INTO materials (name, quantity, unit, status, date) VALUES (?, ?, ?, ?, ?)",
			name, quantity, unit, status, date)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/materials", http.StatusSeeOther)
		return
	}

	tmpl := template.Must(template.ParseFiles("templates/add-material.html"))
	tmpl.Execute(w, nil)
}

func deleteMaterial(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	db.Exec("DELETE FROM materials WHERE id = ?", id)
	http.Redirect(w, r, "/materials", http.StatusSeeOther)
}

func updateMaterial(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		id := r.FormValue("id")
		status := r.FormValue("status")
		db.Exec("UPDATE materials SET status = ? WHERE id = ?", status, id)
		http.Redirect(w, r, "/materials", http.StatusSeeOther)
		return
	}

	id := r.FormValue("id")
	var m Material
	db.QueryRow("SELECT id, name, quantity, unit, status, date FROM materials WHERE id = ?", id).
		Scan(&m.ID, &m.Name, &m.Quantity, &m.Unit, &m.Status, &m.Date)

	tmpl := template.Must(template.ParseFiles("templates/edit-material.html"))
	tmpl.Execute(w, m)
}

// ============== WORKERS HANDLERS ==============

func workersPage(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, name, role, status, date FROM workers ORDER BY date DESC")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var workers []Worker
	for rows.Next() {
		var wk Worker
		if err := rows.Scan(&wk.ID, &wk.Name, &wk.Role, &wk.Status, &wk.Date); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		workers = append(workers, wk)
	}

	tmpl := template.Must(template.ParseFiles("templates/workers.html"))
	tmpl.Execute(w, workers)
}

func addWorker(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		name := r.FormValue("name")
		role := r.FormValue("role")
		date := time.Now().Format("2006-01-02 15:04:05")

		_, err := db.Exec("INSERT INTO workers (name, role, date) VALUES (?, ?, ?)", name, role, date)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/workers", http.StatusSeeOther)
		return
	}

	tmpl := template.Must(template.ParseFiles("templates/add-worker.html"))
	tmpl.Execute(w, nil)
}

func deleteWorker(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	db.Exec("DELETE FROM workers WHERE id = ?", id)
	db.Exec("DELETE FROM attendance WHERE worker_id = ?", id)
	http.Redirect(w, r, "/workers", http.StatusSeeOther)
}

// ============== ATTENDANCE HANDLERS ==============

func attendancePage(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, name, role FROM workers WHERE status = 'Aktif'")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var workers []Worker
	for rows.Next() {
		var wk Worker
		if err := rows.Scan(&wk.ID, &wk.Name, &wk.Role); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		workers = append(workers, wk)
	}

	tmpl := template.Must(template.ParseFiles("templates/attendance.html"))
	tmpl.Execute(w, workers)
}

func checkIn(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		workerID := r.FormValue("worker_id")
		checkInTime := time.Now().Format("15:04:05")
		date := time.Now().Format("2006-01-02")

		// Cek jika sudah ada record hari ini
		var id int
		err := db.QueryRow("SELECT id FROM attendance WHERE worker_id = ? AND date = ?", workerID, date).Scan(&id)

		if err == sql.ErrNoRows {
			// Buat record baru
			db.Exec("INSERT INTO attendance (worker_id, date, check_in, status) VALUES (?, ?, ?, ?)",
				workerID, date, checkInTime, "Sudah Hadir")
		} else {
			// Update check_in jika belum ada
			db.Exec("UPDATE attendance SET check_in = ?, status = ? WHERE id = ?", checkInTime, "Sudah Hadir", id)
		}

		http.Redirect(w, r, "/attendance", http.StatusSeeOther)
		return
	}
}

func checkOut(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		workerID := r.FormValue("worker_id")
		checkOutTime := time.Now().Format("15:04:05")
		date := time.Now().Format("2006-01-02")

		db.Exec("UPDATE attendance SET check_out = ? WHERE worker_id = ? AND date = ?",
			checkOutTime, workerID, date)

		http.Redirect(w, r, "/attendance", http.StatusSeeOther)
		return
	}
}

func attendanceHistory(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`
		SELECT a.id, a.worker_id, w.name, a.date, a.check_in, a.check_out, a.status 
		FROM attendance a
		JOIN workers w ON a.worker_id = w.id
		ORDER BY a.date DESC, w.name
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var records []AttendanceRecord
	for rows.Next() {
		var ar AttendanceRecord
		if err := rows.Scan(&ar.ID, &ar.WorkerID, &ar.Name, &ar.Date, &ar.CheckIn, &ar.CheckOut, &ar.Status); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		records = append(records, ar)
	}

	tmpl := template.Must(template.ParseFiles("templates/attendance-history.html"))
	tmpl.Execute(w, records)
}
