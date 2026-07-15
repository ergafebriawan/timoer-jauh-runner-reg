# Task Checklist: Pendaftaran Event Anniversary 1 Timoer Jauh

Dokumen ini berisi daftar tugas (task list) terstruktur untuk proses pembangunan website pendaftaran event lari **Anniversary 1 Timoer Jauh**, menggunakan arsitektur Svelte (Frontend), Golang (Backend), PostgreSQL (Database), dan Docker.

---

## [x] Tahap 1: Setup Proyek & Arsitektur
- [x] Inisialisasi proyek Backend (Golang) dan konfigurasi koneksi PostgreSQL.
- [x] Inisialisasi proyek Frontend (Svelte/SvelteKit) untuk Peserta dan Admin.
- [x] Setup Docker (Docker Compose) untuk menggabungkan Frontend, Backend, dan Database dalam satu environment.
- [x] Konfigurasi skema Database PostgreSQL:
  - Tabel `participants` (Nama Lengkap, Nama BIB, NIK (Unique), Email, WhatsApp, Alamat, Kontak Darurat, Status Pembayaran).
  - Tabel `admin_users` (Kredensial login admin).
- [x] Setup SMTP untuk pengiriman Email tiket ke peserta.

---

## [x] Tahap 2: Backend API (Golang)
- [x] Pembuatan Endpoint CRUD Pendaftaran (`POST /api/register`).
  - [x] Validasi NIK unik (1 NIK = 1 Pendaftaran).
- [x] Integrasi API Payment Gateway (VA DANA).
  - [x] Generate Virtual Account saat pendaftaran.
  - [x] Endpoint Webhook DANA (`POST /api/payment/callback`) untuk auto-update status pembayaran peserta.
- [x] Generate E-Ticket PDF/HTML dan pengiriman via Email secara otomatis ketika status menjadi "PAID".
- [x] Pembuatan API Panel Admin (Login, Dashboard Stats, List Peserta, Ekspor CSV/Excel, Verifikasi Check-in Scan).

---

## [x] Tahap 3: Frontend Peserta (Svelte)
- [x] Pembuatan komponen UI berdasarkan **Style Guide** (Hero Section, Info Event).
- [x] Pembuatan **Formulir Pendaftaran Data Diri**:
  - Nama Lengkap
  - Nama BIB (Nama di nomor dada)
  - NIK (Input validasi angka)
  - Email (Input Email, validasi format)
  - Nomor WhatsApp (Input Telpon, validasi format)
  - Alamat (Textarea)
  - Kontak Darurat (Nama & Telp)
- [x] Halaman **Pembayaran**:
  - Menampilkan Nomor Virtual Account (VA DANA) dan countdown waktu pembayaran.
  - Status menunggu pembayaran realtime (polling/websocket ke backend).
- [x] Halaman **E-Ticket**:
  - Tampilan tiket dengan Barcode/QR Code (di-generate dinamis di frontend/backend).
  - Tombol simpan tiket sebagai gambar/PDF.

---

## [x] Tahap 4: Panel Admin (Svelte)
- [x] Halaman login admin (`/admin/login`).
- [x] **Dashboard Admin**:
  - Statistik ringkasan (Total Pendaftar, Total Paid, Total Pending).
- [x] **Tabel Pendaftaran**:
  - List data seluruh peserta.
  - Fitur pencarian cepat berdasarkan NIK/Nama/Email.
  - Filter berdasarkan status pembayaran.
- [x] **Ekspor Data**:
  - Tombol download data (CSV/Excel) dari endpoint Golang.
- [x] **Fitur Scan Barcode (Check-In Event)**:
  - Implementasi halaman scanner web-cam (`/admin/scanner`).
  - Call API `POST /api/checkin` setelah QR Code peserta terpindai untuk menandai kehadiran.

---

## [ ] Tahap 5: Testing & Deployment
- [ ] Uji coba End-to-End pendaftaran hingga pembayaran VA DANA (Sandbox).
- [ ] Uji coba auto-email dengan SMTP dan lampiran e-ticket.
- [ ] Deployment ke production menggunakan Docker Container di server.
