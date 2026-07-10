## ✅ CHECKLIST - SETUP DATABASE MYSQL

### STEP 1: PERSIAPAN XAMPP ✓
- [ ] XAMPP sudah terinstall
- [ ] MySQL di XAMPP sudah running
- [ ] Apache di XAMPP sudah running (opsional, untuk phpmyadmin)

### STEP 2: KONFIGURASI DATABASE ✓
- [ ] Edit file `config.go` jika perlu
- [ ] Sesuaikan `DB_USER`, `DB_PASSWORD`, `DB_HOST`, `DB_PORT` sesuai XAMPP Anda
- [ ] Default XAMPP biasanya: `root` (user), kosong (password), `localhost` (host), `3306` (port)

```go
// File: config.go
const (
    DB_USER     = "root"           // Ubah jika berbeda
    DB_PASSWORD = ""               // Isi jika ada password
    DB_HOST     = "localhost"      // Ubah jika berbeda
    DB_PORT     = "3306"           // Ubah jika port berbeda
    DB_NAME     = "construction_project"
)
```

### STEP 3: INSTALL DEPENDENCIES ✓
Jalankan perintah ini di terminal:

```bash
cd c:\Users\user\Documents\golang-dasar\construction-project
go mod tidy
```

Output yang diharapkan:
```
go: downloading github.com/go-sql-driver/mysql v1.7.1
```

### STEP 4: JALANKAN APLIKASI ✓
```bash
go run main.go
```

**Jika berhasil, Anda akan melihat:**
```
==================================================
🏗️  CONSTRUCTION PROJECT MANAGEMENT SYSTEM
==================================================
✓ Terhubung ke database MySQL: construction_project
✓ Database: MySQL (construction_project)
✓ Server berjalan di: http://localhost:8080
==================================================
```

### STEP 5: VERIFIKASI DATABASE ✓
Buka phpMyAdmin: `http://localhost/phpmyadmin`

Cari database `construction_project` di sidebar kiri, Anda akan melihat:
- [ ] Tabel `materials` (Bahan)
- [ ] Tabel `workers` (Pekerja)
- [ ] Tabel `attendance` (Absensi)

### STEP 6: AKSES APLIKASI ✓
- [ ] Buka browser: `http://localhost:8080`
- [ ] Aplikasi siap digunakan!

---

## 🆘 TROUBLESHOOTING

### ❌ Error: "Gagal terhubung ke database"

**Solusi:**
1. Pastikan MySQL XAMPP sudah berjalan
2. Check username & password di `config.go`
3. Jalankan ulang: `go run main.go`

### ❌ Error: "Can't connect to MySQL server on 'localhost' (10061)"

**Solusi:**
1. Start MySQL di XAMPP Control Panel
2. Tunggu beberapa detik sampai status "Running"
3. Jalankan aplikasi lagi

### ❌ Error: "Access denied for user 'root'@'localhost'"

**Solusi:**
1. Buka `config.go`
2. Tambahkan password jika ada:
   ```go
   DB_PASSWORD = "password_anda"
   ```

### ❌ Error: "Database tidak bisa dibuat"

**Solusi:**
1. Buka phpMyAdmin
2. Buat database secara manual:
   - Klik "New"
   - Nama: `construction_project`
   - Collation: `utf8mb4_unicode_ci`
   - Klik "Create"

### ❌ Error: "Package not found: github.com/go-sql-driver/mysql"

**Solusi:**
```bash
go mod tidy
go get -u github.com/go-sql-driver/mysql
```

---

## 📝 INFORMASI PENTING

### File-file Penting:
- `config.go` - Konfigurasi database
- `main.go` - Server utama
- `database.sql` - Script SQL (manual jika perlu)
- `SETUP_DATABASE.md` - Dokumentasi database

### Struktur Database:
```
construction_project (Database)
├── materials (id, name, quantity, unit, status, date)
├── workers (id, name, role, status, date)
└── attendance (id, worker_id, date, check_in, check_out, status)
```

### Port Default:
- MySQL: `3306`
- Aplikasi: `8080`
- phpMyAdmin: `http://localhost/phpmyadmin`

---

## ✨ SIAP DIGUNAKAN!

Jika semua checklist sudah terceklis ✓, aplikasi Anda siap digunakan dengan MySQL XAMPP!

Buka: **http://localhost:8080**

Selamat menggunakan! 🎉
