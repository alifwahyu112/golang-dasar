## 🔄 MIGRASI DARI SQLITE KE MYSQL - RINGKASAN PERUBAHAN

### ✅ File-File yang Diubah

#### 1. `main.go`
- ✓ Ganti import dari `github.com/mattn/go-sqlite3` ke `github.com/go-sql-driver/mysql`
- ✓ Update `sql.Open()` dari SQLite ke MySQL dengan config
- ✓ Tambah function `createDatabase()` untuk auto-create database
- ✓ Update `createTables()` syntax SQL dari SQLite ke MySQL
- ✓ Ganti tipe data: TEXT → VARCHAR, INTEGER → INT, AUTO_INCREMENT syntax
- ✓ Tambah charset `utf8mb4` untuk support emoji & karakter khusus
- ✓ Tambah index pada tabel `attendance` untuk performa lebih baik
- ✓ Tambah pesan startup yang informatif

#### 2. `go.mod`
- ✓ Tambah dependency: `github.com/go-sql-driver/mysql v1.7.1`
- ✓ Hapus dependency SQLite3

### ✅ File-File Baru yang Dibuat

#### 1. `config.go`
File konfigurasi database yang mudah diubah tanpa edit main.go

```go
const (
    DB_USER     = "root"
    DB_PASSWORD = ""
    DB_HOST     = "localhost"
    DB_PORT     = "3306"
    DB_NAME     = "construction_project"
)
```

#### 2. `database.sql`
Script SQL untuk membuat database dan tabel secara manual jika diperlukan

#### 3. `SETUP_DATABASE.md`
Dokumentasi lengkap untuk setup database MySQL

#### 4. `CHECKLIST_SETUP.md`
Checklist langkah-langkah setup (recommended untuk pertama kali)

---

## 🔧 CARA SETUP (RINGKAS)

### 1. Edit `config.go` (Jika diperlukan)
Sesuaikan dengan konfigurasi XAMPP Anda:
```go
DB_USER     = "root"           // Username (default: root)
DB_PASSWORD = ""               // Password (default: kosong)
DB_HOST     = "localhost"      // Host (default: localhost)
DB_PORT     = "3306"           // Port (default: 3306)
```

### 2. Install Dependencies
```bash
cd c:\Users\user\Documents\golang-dasar\construction-project
go mod tidy
```

### 3. Pastikan MySQL XAMPP Running
- Buka XAMPP Control Panel
- Start MySQL

### 4. Jalankan Aplikasi
```bash
go run main.go
```

Aplikasi akan otomatis:
✓ Membuat database `construction_project` (jika belum ada)
✓ Membuat 3 tabel (materials, workers, attendance)
✓ Koneksi ke MySQL

### 5. Akses Aplikasi
Buka browser: `http://localhost:8080`

---

## 📊 PERBANDINGAN SQLite vs MySQL

| Aspek | SQLite | MySQL |
|-------|--------|-------|
| Database | `construction.db` | `construction_project` |
| Driver | `github.com/mattn/go-sqlite3` | `github.com/go-sql-driver/mysql` |
| Connection | File lokal | TCP Connection (localhost:3306) |
| Konfigurasi | Minimal | Via `config.go` |
| Multi-user | ❌ Terbatas | ✅ Support |
| Performance | Baik untuk kecil | Baik untuk besar |
| Backup | Copy file .db | mysqldump command |

---

## 🗄️ DATABASE DETAILS

### Database Name
```
construction_project
```

### Tabel 1: materials (Bahan)
```sql
CREATE TABLE materials (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    quantity INT NOT NULL,
    unit VARCHAR(50) NOT NULL,
    status VARCHAR(50) DEFAULT 'Belum Dipesan',
    date DATETIME NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

### Tabel 2: workers (Pekerja)
```sql
CREATE TABLE workers (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    role VARCHAR(100) NOT NULL,
    status VARCHAR(50) DEFAULT 'Aktif',
    date DATETIME NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

### Tabel 3: attendance (Absensi)
```sql
CREATE TABLE attendance (
    id INT AUTO_INCREMENT PRIMARY KEY,
    worker_id INT NOT NULL,
    date DATE NOT NULL,
    check_in TIME,
    check_out TIME,
    status VARCHAR(50) DEFAULT 'Belum Absen',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY(worker_id) REFERENCES workers(id) ON DELETE CASCADE,
    INDEX idx_worker_date (worker_id, date),
    INDEX idx_date (date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

---

## ✨ KEUNTUNGAN SEKARANG

✅ Menggunakan MySQL XAMPP (lebih profesional)
✅ Auto-create database & tabel saat startup
✅ Konfigurasi mudah via `config.go`
✅ Support multi-user access
✅ Better performance untuk data besar
✅ Support charset UTF-8 (emoji, karakter khusus)
✅ Mudah di-backup di phpmyadmin

---

## 🆘 JIKA ERROR

1. **Baca file**: `SETUP_DATABASE.md`
2. **Cek checklist**: `CHECKLIST_SETUP.md`
3. **Pastikan**:
   - MySQL XAMPP running
   - Config di `config.go` benar
   - Dependencies sudah `go mod tidy`

Selamat! Database sudah terintegrasi dengan MySQL XAMPP! 🎉
