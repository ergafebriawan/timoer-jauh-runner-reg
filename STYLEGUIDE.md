# Style Guide
## Project: Anniversary 1 Timoer Jauh by Timoer Jauh Runners

Style Guide ini dirancang untuk memastikan konsistensi visual di seluruh halaman pendaftaran dan panel admin. Desain berfokus pada estetika yang **dinamis, energetik, premium, dan atletis**, mencerminkan semangat komunitas lari Timoer Jauh Runners. Aplikasi dibangun dengan **Svelte**, disarankan menggunakan framework CSS seperti Tailwind CSS untuk mempermudah implementasi nilai-nilai ini.

---

## 1. Palet Warna (Color Palette)

Kami menggunakan kombinasi warna kontras tinggi yang melambangkan energi lari (Orange Sunset), stabilitas komunitas (Deep Athletic Blue), serta kemewahan (Obsidian Black).

| Kategori | Nama Warna | Nilai HSL / HEX / Tailwind | Deskripsi & Penggunaan |
|---|---|---|---|
| **Primary** | Sunset Orange | `#FF3E0D` / `orange-600` | Warna utama untuk tombol CTA, highlight, dan aksen penting. Melambangkan semangat dan kecepatan. |
| **Secondary** | Deep Athletic Blue | `#152238` / `slate-900` | Warna latar belakang sekunder, navbar, card admin, dan teks utama. Memberikan kesan terpercaya. |
| **Accent** | Neon Volt Green | `#CCFF00` / `lime-400` | Warna aksen penanda status aktif, badge diskon/harga, atau tombol hover. |
| **Neutral Dark** | Obsidian Black | `#0B0F19` / `gray-950` | Latar belakang halaman utama (Dark Mode style). Memberikan kesan premium. |
| **Neutral Light** | Clean White | `#FFFFFF` / `white` | Latar belakang form, text readable, dan area e-ticket. |
| **Status Success**| Mint Emerald | `#27AE60` / `green-500` | Indikator status pembayaran berhasil dibayar via VA DANA. |
| **Status Warning** | Amber Gold | `#F2994A` / `amber-500` | Indikator status menunggu pembayaran (Pending). |

---

## 2. Tipografi (Typography)

Untuk menghadirkan nuansa sporty dan modern, kami merekomendasikan penggunaan Google Fonts berikut:

- **Headings (Judul Utama & Aksen Sporty)**: **Orbitron** atau **Montserrat** (Montserrat Black/Bold untuk heading utama, Orbitron untuk nomor BIB/angka/barcode/Virtual Account).
- **Body Text (Konten, Form, Tabel)**: **Plus Jakarta Sans** atau **Inter** (sangat mudah dibaca di mobile browser).

### Skala Tipografi:
- `h1` (Hero Title): `2.5rem` to `3.5rem` (Bold, Uppercase)
- `h2` (Section Title): `1.8rem` to `2.2rem` (SemiBold)
- `h3` (Card Title): `1.25rem` to `1.5rem` (Medium)
- `body` (Deskripsi / Text): `1rem` (Regular, line-height 1.6)

---

## 3. Komponen UI & Layout (Svelte Components)

### A. Desain Latar Belakang & Efek Glassmorphism
- Untuk memberikan kesan premium, gunakan latar belakang gelap (`Obsidian Black`) dengan aksen blur.
- Style untuk Card container (misal komponen `<Card />`):
  ```css
  background: rgba(21, 34, 56, 0.6);
  backdrop-filter: blur(16px);
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 16px;
  ```

### B. Tombol (Buttons)
- **Primary Button `<Button variant="primary">`**:
  - Background: Gradasi Sunset Orange ke Deep Red (`linear-gradient(135deg, #FF3E0D 0%, #D32F2F 100%)`).
  - Text: Putih, Tebal, Uppercase.
  - Hover: Transisi Svelte halus (`transition: all 0.3s`), membesar (`transform: scale(1.03)`).

### C. Kolom Input Formulir (Form Fields)
- Harus mengakomodasi input baru: **NIK (Validasi Angka Khusus)** dan **Nama BIB**.
- Input field harus lebar penuh, memiliki padding yang nyaman (`12px 16px`).
- Label input diletakkan di atas dengan teks yang kontras, ditandai tanda bintang merah `*` untuk field wajib diisi.

### D. Tampilan Virtual Account & Pembayaran
- Nomor Virtual Account (VA DANA) harus ditampilkan dalam font besar (Monospace/Orbitron) dengan tombol `<Copy to Clipboard />` di sebelahnya.
- Tampilkan *countdown timer* berwarna oranye untuk batas waktu pembayaran VA.

### E. E-Ticket & Barcode Area
- Tiket dirancang seperti kartu fisik premium yang mudah disimpan atau di-screenshot.
- Dikirim dalam format responsif, sehingga dapat dilihat dengan baik di email (desain tabel HTML).
