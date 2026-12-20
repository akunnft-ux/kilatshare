# KilatShare — Transfer File Lokal Cepat (Lubuntu & Windows 11)

Aplikasi **single binary** berbasis Go (~6–8 MB) untuk memindahkan file **2 arah** antara laptop dan HP Android lewat **Hotspot HP atau Wi-Fi**, **100% offline** tanpa internet dan tanpa install aplikasi di HP.

## Fitur Utama
- **Klik 2 kali langsung jalan** — otomatis buka browser dan tampilkan QR Code.
- **2 Arah** — kirim file/video besar dari HP → laptop (streaming langsung ke disk, irit RAM) maupun laptop → HP.
- **Kirim Teks / Link Cepat** — tempel dan salin URL atau catatan antar perangkat.
- **Auto-detect IP Hotspot & Wi-Fi** — otomatis memilih alamat lokal (tersedia dropdown jika ada lebih dari 1 adapter).
- **PIN 4 digit opsional** — bisa dinyalakan 1 klik dari laptop jika berada di Wi-Fi publik.
- **Folder otomatis** — semua file tersimpan di `Downloads/KilatShare`.

## Cara Build Tanpa Install Go di Laptop (GitHub Actions)
1. Buat repository baru di GitHub (public atau private).
2. Ekstrak semua isi ZIP ini ke dalam repository tersebut lalu push ke branch `main`.
3. Buka tab **Actions** → pilih workflow **Build KilatShare (Windows 11 & Lubuntu)** (otomatis jalan saat push).
4. Setelah selesai (~1 menit), download kedua file dari bagian **Artifacts**:
   - `KilatShare-Windows-11` → `KilatShare-Windows-x64.exe`
   - `KilatShare-Lubuntu` → `KilatShare-Lubuntu-x64`

## Cara Pakai di Windows 11
1. Taruh `KilatShare-Windows-x64.exe` di Desktop.
2. **Klik 2 kali** file `.exe` tersebut.
3. Jika muncul popup **Windows Defender Firewall**, centang **Private networks** lalu klik **Allow access**.
4. Browser otomatis terbuka menampilkan QR Code → scan dari HP.

## Cara Pakai di Lubuntu
1. Taruh `KilatShare-Lubuntu-x64` satu folder dengan `install-desktop-lubuntu.sh`.
2. Jalankan sekali lewat terminal:
   ```bash
   bash install-desktop-lubuntu.sh
   ```
3. Ikon **KilatShare** akan muncul di Desktop — tinggal **klik 2 kali** kapan saja dibutuhkan.
4. *(Jika pakai firewall `ufw`)* izinkan port lokal sekali:
   ```bash
   sudo ufw allow 8080/tcp
   ```
