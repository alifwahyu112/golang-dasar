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

// Helper function untuk parse template dengan custom functions
func parseTemplate(filename string) *template.Template {
	funcMap := template.FuncMap{
		"add": func(a, b int) int {
			return a + b
		},
	}
	fullPath := "templates/" + filename
	return template.Must(template.New(filename).Funcs(funcMap).ParseFiles(fullPath))
}

func init() {
	var err error
	// Buat DSN (Data Source Name) dari config
	var dsn string
	if DB_PASSWORD == "" {
		dsn = fmt.Sprintf("%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=True",
			DB_USER, DB_HOST, DB_PORT)
	} else {
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=True",
			DB_USER, DB_PASSWORD, DB_HOST, DB_PORT)
	}

	// Koneksi awal ke MySQL (tanpa database spesifik)
	dbTemp, err := sql.Open("mysql", dsn)
	if err != nil {
		panic("❌ Error membuka koneksi MySQL: " + err.Error())
	}
	defer dbTemp.Close()

	// Test koneksi
	if err := dbTemp.Ping(); err != nil {
		panic("❌ Gagal terhubung ke MySQL: " + err.Error())
	}

	fmt.Println("✓ Terhubung ke MySQL server")

	// Buat database
	createDatabase()

	// Sekarang koneksi ke database spesifik
	if DB_PASSWORD == "" {
		dsn = fmt.Sprintf("%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True",
			DB_USER, DB_HOST, DB_PORT, DB_NAME)
	} else {
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True",
			DB_USER, DB_PASSWORD, DB_HOST, DB_PORT, DB_NAME)
	}

	db, err = sql.Open("mysql", dsn)
	if err != nil {
		panic("❌ Error membuka koneksi MySQL ke database: " + err.Error())
	}

	// Test koneksi ke database
	if err := db.Ping(); err != nil {
		panic("❌ Gagal terhubung ke database: " + err.Error())
	}

	fmt.Println("✓ Terhubung ke database: " + DB_NAME)

	createTables()
	fmt.Println("✓ Tabel-tabel berhasil disiapkan")
}

func createDatabase() {
	// Buat database jika belum ada
	var dsn string
	if DB_PASSWORD == "" {
		dsn = fmt.Sprintf("%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=True",
			DB_USER, DB_HOST, DB_PORT)
	} else {
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=True",
			DB_USER, DB_PASSWORD, DB_HOST, DB_PORT)
	}

	dbCreate, err := sql.Open("mysql", dsn)
	if err != nil {
		panic("❌ Error koneksi untuk membuat database: " + err.Error())
	}
	defer dbCreate.Close()

	createSQL := fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", DB_NAME)
	if _, err := dbCreate.Exec(createSQL); err != nil {
		panic("❌ Gagal membuat database: " + err.Error())
	}

	fmt.Println("✓ Database '" + DB_NAME + "' siap")
}

func createTables() {
	materialsTable := `
	CREATE TABLE IF NOT EXISTS materials (
		id INT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		quantity INT NOT NULL,
		unit VARCHAR(50) NOT NULL,
		status VARCHAR(50) DEFAULT 'Belum Dipesan',
		date DATETIME NOT NULL,
		KEY idx_status (status),
		KEY idx_date (date)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
	`

	workersTable := `
	CREATE TABLE IF NOT EXISTS workers (
		id INT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		role VARCHAR(100) NOT NULL,
		status VARCHAR(50) DEFAULT 'Aktif',
		date DATETIME NOT NULL,
		KEY idx_status (status),
		KEY idx_date (date)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
	`

	attendanceTable := `
	CREATE TABLE IF NOT EXISTS attendance (
		id INT AUTO_INCREMENT PRIMARY KEY,
		worker_id INT NOT NULL,
		date DATE NOT NULL,
		check_in TIME NULL,
		check_out TIME NULL,
		status VARCHAR(50) DEFAULT 'Belum Absen',
		FOREIGN KEY(worker_id) REFERENCES workers(id) ON DELETE CASCADE,
		UNIQUE KEY unique_worker_date (worker_id, date),
		KEY idx_date (date)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
	`

	_, err1 := db.Exec(materialsTable)
	if err1 != nil && !isTableExistsError(err1) {
		fmt.Println("⚠️  Warning membuat tabel materials:", err1)
	}

	_, err2 := db.Exec(workersTable)
	if err2 != nil && !isTableExistsError(err2) {
		fmt.Println("⚠️  Warning membuat tabel workers:", err2)
	}

	_, err3 := db.Exec(attendanceTable)
	if err3 != nil && !isTableExistsError(err3) {
		fmt.Println("⚠️  Warning membuat tabel attendance:", err3)
	}
}

func isTableExistsError(err error) bool {
	return err.Error() == "Error 1050: Table 'materials' already exists" ||
		err.Error() == "Error 1050: Table 'workers' already exists" ||
		err.Error() == "Error 1050: Table 'attendance' already exists"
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
	
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Printf("❌ Server Error: %v\n", err)
		panic(err)
	}
}

func home(w http.ResponseWriter, r *http.Request) {
	tmpl := parseTemplate("index.html")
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

	tmpl := parseTemplate("materials.html")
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

	tmpl := parseTemplate("add-material.html")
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
		_, err := db.Exec("UPDATE materials SET status = ? WHERE id = ?", status, id)
		if err != nil {
			http.Error(w, "Error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/materials", http.StatusSeeOther)
		return
	}

	id := r.FormValue("id")
	var m Material
	err := db.QueryRow("SELECT id, name, quantity, unit, status, date FROM materials WHERE id = ?", id).
		Scan(&m.ID, &m.Name, &m.Quantity, &m.Unit, &m.Status, &m.Date)

	if err != nil {
		http.Error(w, "Material tidak ditemukan: "+err.Error(), http.StatusNotFound)
		return
	}

	tmpl := parseTemplate("edit-material.html")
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

	tmpl := parseTemplate("workers.html")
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

	tmpl := parseTemplate("add-worker.html")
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

	tmpl := parseTemplate("attendance.html")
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
			_, execErr := db.Exec("INSERT INTO attendance (worker_id, date, check_in, status) VALUES (?, ?, ?, ?)",
				workerID, date, checkInTime, "Sudah Hadir")
			if execErr != nil {
				http.Error(w, "Error check-in: "+execErr.Error(), http.StatusInternalServerError)
				return
			}
		} else if err == nil {
			// Update check_in jika belum ada
			_, execErr := db.Exec("UPDATE attendance SET check_in = ?, status = ? WHERE id = ?", checkInTime, "Sudah Hadir", id)
			if execErr != nil {
				http.Error(w, "Error check-in: "+execErr.Error(), http.StatusInternalServerError)
				return
			}
		} else {
			http.Error(w, "Error: "+err.Error(), http.StatusInternalServerError)
			return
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

		_, err := db.Exec("UPDATE attendance SET check_out = ? WHERE worker_id = ? AND date = ?",
			checkOutTime, workerID, date)
		if err != nil {
			http.Error(w, "Error check-out: "+err.Error(), http.StatusInternalServerError)
			return
		}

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

	tmpl := parseTemplate("attendance-history.html")
	tmpl.Execute(w, records)
}
