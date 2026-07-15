# Product Requirements Document (PRD)
## Project: Anniversary 1 Timoer Jauh Registration Web App
**Oleh: Komunitas Timoer Jauh Runners**

---

## 1. Pendahuluan & Latar Belakang
Dalam rangka merayakan hari jadi yang pertama, komunitas **Timoer Jauh Runners** akan menyelenggarakan event lari bertajuk **"Anniversary 1 Timoer Jauh"**. Untuk mempermudah proses pendaftaran, diperlukan sebuah platform pendaftaran event lari berbasis web yang sederhana, intuitif, dan tidak memerlukan pembuatan akun/login bagi peserta (seperti alur gelar.in). Pendaftaran harus mudah diakses baik dari perangkat mobile maupun desktop, dilengkapi dengan sistem konfirmasi pembayaran serta panel admin untuk manajemen data peserta.

---

## 2. Tujuan Produk
- Menyediakan alur pendaftaran event lari yang cepat (less-friction) tanpa perlu login/register bagi peserta.
- Mengumpulkan data diri peserta secara akurat.
- Memfasilitasi konfirmasi pembayaran otomatis (intergrasi dengan Virtual Account DANA).
- Menghasilkan bukti pendaftaran berupa E-Ticket unik yang dilengkapi Barcode/QR Code untuk verifikasi saat hari H.
- Menyediakan panel admin yang aman untuk mengelola data pendaftaran peserta dan melakukan verifikasi tiket.

---

## 3. Profil Pengguna (User Personas)
1. **Calon Peserta Lari**: Runner yang ingin mendaftar dengan cepat, melakukan pembayaran, dan langsung mendapatkan e-ticket dengan barcode.
2. **Admin Event**: Panitia dari Komunitas Timoer Jauh Runners yang bertugas memverifikasi pembayaran peserta, melihat statistik pendaftaran, mengekspor data peserta, dan memindai barcode tiket peserta di lokasi event.

---

## 4. Alur Pengguna (User Flow)

### A. Alur Peserta (Tanpa Login)
```mermaid
graph TD
    A[Landing Page: Informasi Event] --> B[Formulir Data Diri]
    B --> C[Halaman Pembayaran & Upload Bukti]
    C --> D[Halaman Pending/Konfirmasi]
    D -->|Setelah Admin Verifikasi| E[E-Ticket dengan Barcode/QR]
```

1. **Landing Page**: Peserta melihat nama event, deskripsi lengkap, waktu dan tanggal, daftar benefit (jersey, medali, refreshment, dll.), serta harga tiket. Peserta mengklik tombol **"Daftar Sekarang"**.
2. **Formulir Pendaftaran**: Peserta mengisi data diri (Nama Lengkap, Nama BIB, NIK (harus Unique), Email, Nomor WhatsApp, Alamat, Kontak Darurat). setiap orang hanya bisa mendaftar satu saja dengan NIK yang berbeda
3. **Pembayaran**: Peserta diarahkan ke halaman instruksi pembayaran (VA DANA) dan mengunggah foto bukti pembayaran.
4. **Halaman Tiket & Barcode**: Setelah bukti diunggah, status pendaftaran menjadi "Menunggu Verifikasi". Ketika admin menyetujui pendaftaran, peserta menerima E-Ticket berisi data pendaftaran dan **Barcode/QR Code** unik melalui email / tautan langsung yang dapat diunduh/disimpan sebagai tanda bukti peserta.

### B. Alur Admin
1. **Admin Login**: Masuk ke panel admin menggunakan kredensial aman.
2. **Dashboard**: Melihat total pendaftar, jumlah yang sudah bayar, jumlah pending, dan statistik ukuran jersey.
3. **Manajemen Pendaftaran**: 
   - Melihat daftar peserta lengkap.
   - Mengubah status pendaftaran (Pending -> Approved / Rejected).
   - Detail data peserta beserta bukti pembayaran yang diunggah.
   - Ekspor data ke format Excel / CSV.
4. **Verifikasi Tiket**: Fitur scan barcode/QR code langsung melalui kamera web/HP admin untuk mencatat kehadiran peserta di lokasi event (Check-in).

---

## 5. Spesifikasi Fitur (Feature Requirements)

### 5.1. Fitur Utama Peserta (Frontend)
| Fitur | Deskripsi | Kategori |
|---|---|---|
| **Event Showcase** | Menampilkan judul event, deskripsi detail, countdown event, daftar benefit (dalam bentuk grid visual), dan harga tiket. | Must Have |
| **Registration Form** | Validasi input formulir: nama lengkap, nama BIB, NIK, email valid, nomor WhatsApp aktif, Alamat, nama kontak darurat, dan nomor telp darurat. | Must Have |
| **Payment Gateway** | Pembayaran otomatis terintergrasi dengan API VA DANA | Must Have |
| **Direct Ticket Access** | Tautan unik tiket peserta yang dapat diakses kembali menggunakan kombinasi Email/Nomor WA (untuk peserta yang kehilangan tiketnya) ATAU TIKET SETELAH REGIOSTRASI BERHASIL DIKIRIM KE EMAIL PERSERTA. | Must Have |
| **E-Ticket Generator** | Halaman E-ticket yang menampilkan detail registrasi, nomor BIB/peserta unik, dan Barcode/QR Code yang di-generate secara dinamis. | Must Have |
| **Download E-Ticket** | Tombol untuk menyimpan E-Ticket sebagai file gambar (PNG) atau PDF langsung dari browser. | Should Have |

### 5.2. Fitur Panel Admin
| Fitur | Deskripsi | Kategori |
|---|---|---|
| **Admin Authentication** | Halaman login admin yang aman dengan username & password. | Must Have |
| **Dashboard Analytics** | Metrik ringkasan: Total Terdaftar, Total Menunggu Verifikasi, Pendapatan Total, Grafik Ukuran Jersey. | Must Have |
| **Registration List Table** | Tabel interaktif yang menampilkan daftar semua pendaftar, status pembayaran, filter berdasarkan status (Pending/Approved/Rejected), pencarian berdasarkan nama/email. | Must Have |
| **Payment Verification Action** | Tombol aksi cepat untuk menyetujui (Approve) atau menolak (Reject) pendaftaran setelah melihat bukti pembayaran. | Must Have |
| **Data Export** | Ekspor seluruh data pendaftar ke file CSV atau Excel untuk keperluan pencetakan BIB / logistik jersey. | Must Have |
| **Ticket Scanner Tool** | Halaman pemindai QR/Barcode menggunakan kamera perangkat untuk check-in peserta secara real-time pada saat event berlangsung. | Should Have |

---

## 6. Persyaratan Non-Fungsional (Non-Functional Requirements)
- **Desain Responsif (Mobile-First)**: Karena pendaftaran lari sering diakses lewat smartphone saat berjalan atau dari chat grup WA komunitas.
- **Keamanan Data**: Data peserta tidak boleh dapat diakses oleh publik secara bebas; hanya admin yang memiliki akses ke daftar lengkap. E-ticket hanya dapat diakses melalui link unik tokenized.
- **Performa & Kecepatan**: Waktu pemuatan halaman di bawah 2 detik untuk memastikan kenyamanan pendaftaran.
- **Teknologi**: Menggunakan arsitektur modern (frontend peserta: svelte, frontend admin:svelte, backend: golang, database: postgreSQL, container: docker).

---

## 7. Kriteria Penerimaan (Acceptance Criteria)
1. Peserta dapat mendaftar dari awal sampai selesai (mendapatkan e-ticket pending) dalam waktu kurang dari 3 menit tanpa bug.
2. Gambar bukti transfer berhasil diunggah dan dapat dilihat dengan jelas oleh Admin di Panel Admin.
3. Saat admin mengubah status menjadi "Approved", E-Ticket peserta secara otomatis memperbarui statusnya dan memunculkan Barcode aktif.
4. Scan barcode dari handphone admin mendeteksi data peserta yang valid dan mencatat waktu check-in.
