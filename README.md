# KilatShare — Fast Local File Transfer (Lubuntu & Windows 11)

A **single-binary** Go app (~6–8 MB) for **two-way** file transfer between a laptop and an Android phone over a **phone hotspot or Wi-Fi**, **100% offline** with no internet and no app installation on the phone.

## Main Features
- **Double-click and go** — automatically opens the browser and displays a QR code.
- **Two-way** — send large files/videos from phone → laptop (streamed straight to disk, low RAM usage) and laptop → phone.
- **Quick Text / Link Send** — paste and copy URLs or notes between devices.
- **Auto-detect hotspot & Wi-Fi IP** — automatically picks the local address (dropdown available if more than one adapter).
- **Optional 4-digit PIN** — enable with one click from the laptop when on public Wi-Fi.
- **Automatic folder** — all files are saved to `Downloads/KilatShare`.

## Build Without Installing Go on Your Laptop (GitHub Actions)
1. Create a new repository on GitHub (public or private).
2. Extract all contents of this ZIP into the repository and push to the `main` branch.
3. Open the **Actions** tab → select the **Build KilatShare (Windows 11 & Lubuntu)** workflow (runs automatically on push).
4. When finished (~1 minute), download both files from **Artifacts**:
   - `KilatShare-Windows-11` → `KilatShare-Windows-x64.exe`
   - `KilatShare-Lubuntu` → `KilatShare-Lubuntu-x64`

## Usage on Windows 11
1. Place `KilatShare-Windows-x64.exe` on your Desktop.
2. **Double-click** the `.exe` file.
3. If the **Windows Defender Firewall** popup appears, check **Private networks** and click **Allow access**.
4. The browser opens automatically showing a QR code → scan it from your phone.

## Usage on Lubuntu
1. Put `KilatShare-Lubuntu-x64` in the same folder as `install-desktop-lubuntu.sh`.
2. Run once from the terminal:
   ```bash
   bash install-desktop-lubuntu.sh
   ```
3. The **KilatShare** icon appears on the Desktop — just **double-click** it whenever needed.
4. *(If using the `ufw` firewall)* allow the local port once:
   ```bash
   sudo ufw allow 8080/tcp
   ```
