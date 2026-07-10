-- ============================================
-- SCRIPT SQL UNTUK CONSTRUCTION PROJECT DB
-- Jalankan di MySQL XAMPP phpmyadmin
-- ============================================

-- Buat Database
CREATE DATABASE IF NOT EXISTS construction_project 
CHARACTER SET utf8mb4 
COLLATE utf8mb4_unicode_ci;

-- Gunakan Database
USE construction_project;

-- Tabel: materials (Bahan)
CREATE TABLE IF NOT EXISTS materials (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    quantity INT NOT NULL,
    unit VARCHAR(50) NOT NULL,
    status VARCHAR(50) DEFAULT 'Belum Dipesan',
    date DATETIME NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Tabel: workers (Pekerja)
CREATE TABLE IF NOT EXISTS workers (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    role VARCHAR(100) NOT NULL,
    status VARCHAR(50) DEFAULT 'Aktif',
    date DATETIME NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Tabel: attendance (Absensi)
CREATE TABLE IF NOT EXISTS attendance (
    id INT AUTO_INCREMENT PRIMARY KEY,
    worker_id INT NOT NULL,
    date DATE NOT NULL,
    check_in TIME,
    check_out TIME,
    status VARCHAR(50) DEFAULT 'Belum Absen',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY(worker_id) REFERENCES workers(id) ON DELETE CASCADE,
    INDEX idx_worker_date (worker_id, date),
    INDEX idx_date (date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ============================================
-- Contoh Data (Optional - untuk testing)
-- ============================================

-- INSERT INTO materials (name, quantity, unit, status, date) VALUES 
-- ('Semen', 50, 'Kg', 'Sudah Tiba', NOW()),
-- ('Pasir', 100, 'Kg', 'Dalam Perjalanan', NOW()),
-- ('Besi', 20, 'Pcs', 'Sudah Dipesan', NOW());

-- INSERT INTO workers (name, role, status, date) VALUES 
-- ('Budi Santoso', 'Ketua Tim', 'Aktif', NOW()),
-- ('Ahmad Herianto', 'Tukang Batu', 'Aktif', NOW()),
-- ('Suryanto', 'Tukang Kayu', 'Aktif', NOW());

-- ============================================
-- Selesai! Database siap digunakan
-- ============================================
