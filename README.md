# 🏗️ Sistem Manajemen Proyek Pembangunan Rumah

Aplikasi web server untuk mengelola proyek pembangunan rumah dengan fitur pencatatan bahan, manajemen pekerja, dan sistem absensi.

## 📋 Fitur Utama

- **📦 Kelola Bahan**: Catat dan pantau semua bahan yang dibutuhkan dengan status pengadaan
- **👷 Kelola Pekerja**: Daftarkan data pekerja dengan posisi/jabatan
- **✓ Absensi Harian**: Check-in dan check-out untuk mencatat kehadiran pekerja
- **📊 Riwayat Absensi**: Lihat laporan lengkap absensi pekerja
- **🎨 Interface Modern**: Desain yang user-friendly dan responsif

## 🛠️ Teknologi yang Digunakan

- **Backend**: Go (Golang) 1.21+
- **Database**: SQLite3
- **Frontend**: HTML5, CSS3, JavaScript
- **Framework**: Net/http (Built-in Go)

## 📁 Struktur Folder

```
construction-project/
├── main.go                 # Server utama
├── go.mod                  # Go module dependencies
├── construction.db         # Database SQLite (auto-generated)
├── templates/              # HTML templates
│   ├── index.html         # Beranda
│   ├── materials.html     # Daftar bahan
│   ├── add-material.html  # Tambah bahan
│   ├── edit-material.html # Edit bahan
│   ├── workers.html       # Daftar pekerja
│   ├── add-worker.html    # Tambah pekerja
│   ├── attendance.html    # Absensi harian
│   └── attendance-history.html  # Riwayat absensi
├── static/                 # File statis
│   └── css/
│       └── style.css      # Styling aplikasi
└── README.md              # Dokumentasi ini
```

## 🚀 Cara Menjalankan

### Prasyarat
- Go 1.21 atau lebih tinggi
- SQLite3 (biasanya sudah terinstall di Windows/Mac/Linux)

### Langkah-Langkah Setup

1. **Navigasi ke folder proyek**:
   ```bash
   cd c:\Users\user\Documents\golang-dasar\construction-project
   ```

2. **Download dependencies**:
   ```bash
   go mod tidy
   ```
   
   atau gunakan:
   ```bash
   go get github.com/mattn/go-sqlite3
   ```

3. **Jalankan server**:
   ```bash
   go run main.go
   ```

4. **Akses aplikasi**:
   Buka browser dan kunjungi: `http://localhost:8080`

### Build untuk Production

Untuk membuat executable file:

**Windows**:
```bash
go build -o construction-project.exe
./construction-project.exe
```

**Mac/Linux**:
```bash
go build -o construction-project
./construction-project
```

## 📱 Menu Aplikasi

### 1. Beranda
- Dashboard dengan ringkasan fitur
- Link cepat ke setiap menu

### 2. Kelola Bahan
- **Lihat Bahan**: Daftar semua bahan dengan status
- **Tambah Bahan**: Input bahan baru dengan detail
- **Edit Status**: Update status pengadaan bahan
- **Hapus**: Hapus data bahan yang tidak perlu

**Status Bahan**:
- Belum Dipesan
- Sudah Dipesan
- Dalam Perjalanan
- Sudah Tiba

**Satuan yang Tersedia**:
- Kilogram (Kg)
- Liter
- Pieces (Pcs)
- Pack
- Dus
- Meter
- Meter Kubik (M³)

### 3. Kelola Pekerja
- **Lihat Pekerja**: Daftar semua pekerja aktif
- **Tambah Pekerja**: Daftarkan pekerja baru
- **Hapus**: Hapus data pekerja

**Posisi/Jabatan yang Tersedia**:
- Ketua Tim
- Tukang Batu
- Tukang Kayu
- Tukang Cat
- Tukang Listrik
- Tukang Pipa
- Pekerja Umum
- Mandor
- Lainnya

### 4. Absensi Harian
- **Check-In**: Catat kehadiran pekerja
- **Check-Out**: Catat kepulangan pekerja
- Otomatis mencatat jam dan tanggal

### 5. Riwayat Absensi
- Lihat semua data absensi pekerja
- Filter berdasarkan tanggal dan nama pekerja
- Export data (fitur tambahan)

## 💾 Database Schema

### Tabel: materials
```sql
CREATE TABLE materials (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    quantity INTEGER NOT NULL,
    unit TEXT NOT NULL,
    status TEXT DEFAULT 'Belum Dipesan',
    date TEXT NOT NULL
);
```

### Tabel: workers
```sql
CREATE TABLE workers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    role TEXT NOT NULL,
    status TEXT DEFAULT 'Aktif',
    date TEXT NOT NULL
);
```

### Tabel: attendance
```sql
CREATE TABLE attendance (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    worker_id INTEGER NOT NULL,
    date TEXT NOT NULL,
    check_in TEXT,
    check_out TEXT,
    status TEXT DEFAULT 'Belum Absen',
    FOREIGN KEY(worker_id) REFERENCES workers(id)
);
```

## 🔧 Troubleshooting

### Error: "cannot find package github.com/mattn/go-sqlite3"
**Solusi**: 
```bash
go get -u github.com/mattn/go-sqlite3
go mod tidy
```

### Error: Port 8080 sudah digunakan
**Solusi**: Ubah port di file main.go pada line `http.ListenAndServe(":8080", nil)` menjadi port lain, misalnya `:8081`

### Database tidak terupdate
**Solusi**: Hapus file `construction.db` dan jalankan server lagi, database akan dibuat otomatis

## 📝 Fitur Tambahan (Future Development)

- [ ] Export data ke PDF/Excel
- [ ] Laporan bulanan
- [ ] User authentication
- [ ] Multi-user access
- [ ] Mobile app
- [ ] Dashboard dengan statistik
- [ ] Backup database otomatis
- [ ] Email notification

## 📄 Lisensi

Bebas digunakan untuk keperluan personal dan komersial.

## 👨‍💻 Pengembang

Dibuat dengan ❤️ menggunakan Go

---

**Versi**: 1.0.0  
**Last Updated**: 2024
