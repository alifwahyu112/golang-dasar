## 🗄️ SETUP DATABASE MYSQL - XAMPP

### STEP 1: Pastikan XAMPP sudah berjalan
```
- Start Apache
- Start MySQL
```

### STEP 2: Buka phpMyAdmin
```
Buka browser: http://localhost/phpmyadmin
Login dengan:
  Username: root
  Password: (kosongkan jika default XAMPP)
```

### STEP 3: Buat Database (Pilih Salah Satu)

#### OPSI A: Buat Manual via phpMyAdmin
1. Di phpMyAdmin, klik "New" atau "Buat Database"
2. Nama Database: `construction_project`
3. Collation: `utf8mb4_unicode_ci`
4. Klik "Create"

#### OPSI B: Buat via Query
1. Buka tab "SQL" di phpMyAdmin
2. Copy-paste isi file `database.sql`
3. Klik "Go"

#### OPSI C: Otomatis (Aplikasi akan membuat saat startup)
Aplikasi Go akan otomatis membuat database jika belum ada saat dijalankan

---

### STEP 4: Update Connection String (Jika Perlu)

Buka file `main.go` dan lihat baris:

```go
dsn := "root:@tcp(localhost:3306)/construction_project?charset=utf8mb4&parseTime=True"
```

**Format**: `username:password@tcp(host:port)/database`

**Contoh berbeda:**
- Default XAMPP: `root:@tcp(localhost:3306)/construction_project`
- Dengan password: `root:password123@tcp(localhost:3306)/construction_project`
- Port beda: `root:@tcp(localhost:3307)/construction_project`

---

### STEP 5: Install MySQL Driver untuk Go

Jalankan di terminal:
```bash
cd c:\Users\user\Documents\golang-dasar\construction-project
go mod tidy
```

atau:
```bash
go get -u github.com/go-sql-driver/mysql
```

---

### STEP 6: Jalankan Aplikasi

```bash
go run main.go
```

Jika berhasil, Anda akan melihat:
```
Server berjalan di http://localhost:8080
```

---

### TROUBLESHOOTING

**Error: "Access denied for user 'root'@'localhost'"**
→ Update password di DSN: `root:password@tcp(localhost:3306)/...`

**Error: "Unknown database 'construction_project'"**
→ Aplikasi akan auto-create, jika tidak bisa, buat manual via phpMyAdmin

**Error: "Can't connect to MySQL server"**
→ Pastikan MySQL XAMPP sudah running

**Error: "Driver not found"**
→ Jalankan: `go mod tidy` dan `go get github.com/go-sql-driver/mysql`

---

### ✅ VERIFIKASI DATABASE BERHASIL DIBUAT

1. Buka phpMyAdmin
2. Di sidebar kiri, cari database: `construction_project`
3. Klik untuk expand, Anda akan melihat 3 tabel:
   - `materials` (Bahan)
   - `workers` (Pekerja)
   - `attendance` (Absensi)

---

### 📝 TABEL STRUCTURE

**materials**
- id (INT) - Primary Key
- name (VARCHAR) - Nama bahan
- quantity (INT) - Jumlah
- unit (VARCHAR) - Satuan
- status (VARCHAR) - Status pengadaan
- date (DATETIME) - Tanggal input

**workers**
- id (INT) - Primary Key
- name (VARCHAR) - Nama pekerja
- role (VARCHAR) - Posisi/Jabatan
- status (VARCHAR) - Status pekerja
- date (DATETIME) - Tanggal bergabung

**attendance**
- id (INT) - Primary Key
- worker_id (INT) - FK ke workers
- date (DATE) - Tanggal absensi
- check_in (TIME) - Jam masuk
- check_out (TIME) - Jam pulang
- status (VARCHAR) - Status absensi

---

Sekarang aplikasi siap digunakan dengan database MySQL! 🎉
