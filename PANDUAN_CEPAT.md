## 🚀 PANDUAN CEPAT MEMULAI

Ikuti langkah-langkah ini untuk menjalankan aplikasi:

### STEP 1: Buka PowerShell/Terminal
```
Buka folder project di terminal atau Command Prompt
```

### STEP 2: Download Library yang Diperlukan
```bash
go mod tidy
```
atau
```bash
go get github.com/mattn/go-sqlite3
```

### STEP 3: Jalankan Server
```bash
go run main.go
```

Anda akan melihat pesan: `Server berjalan di http://localhost:8080`

### STEP 4: Buka di Browser
Kunjungi: **http://localhost:8080**

---

## 📖 PENGGUNAAN DASAR

### 🆕 Menambah Bahan:
1. Klik "📦 Kelola Bahan"
2. Klik tombol "+ Tambah Bahan"
3. Isi form: Nama, Jumlah, Satuan, Status
4. Klik Simpan

### 🆕 Menambah Pekerja:
1. Klik "👷 Kelola Pekerja"
2. Klik tombol "+ Tambah Pekerja"
3. Isi Nama dan Posisi/Jabatan
4. Klik Simpan

### ✓ Absensi Pekerja:
1. Klik "✓ Absensi Harian"
2. Klik tombol "✓ Check-In" untuk kehadiran pekerja
3. Klik "✕ Check-Out" saat pekerja pulang
4. Lihat riwayat di "📋 Riwayat Absensi"

---

## ❌ STOP/MATIKAN SERVER

Tekan `CTRL + C` di terminal untuk menghentikan server

---

## 🐛 MASALAH UMUM

**Q: Port 8080 sudah dipakai?**
A: Ubah di main.go baris terakhir ke port lain, misalnya `:8081`

**Q: Error SQLite3?**
A: Install ulang dengan: `go get -u github.com/mattn/go-sqlite3`

**Q: Data tidak tersimpan?**
A: Pastikan folder project memiliki izin akses (write permission)

---

## 📞 FILE PENTING

- `main.go` → File server utama
- `construction.db` → Database (auto-created)
- `templates/` → Halaman HTML
- `static/css/style.css` → Styling

Selamat menggunakan! 🎉
