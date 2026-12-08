# OpenINZONE

OpenINZONE 是給 Sony INZONE 耳機、真無線耳機、滑鼠與鍵盤使用的原生 Linux 控制與桌面輔助工具（分支自 [`patyhank/linzone-hub`](https://github.com/patyhank/linzone-hub)）。

專案提供深色 Obsidian + Electric Violet 配色的 Wails/Svelte GUI、原生 `StatusNotifierItem` 系統列圖示、**KDE Plasma 6 桌面小工具（Plasmoid）**、Go CLI、多發行版打包腳本，以及可選的 DKMS kernel module（把支援的 INZONE 電量註冊成 Linux `power_supply` 給 UPower 使用）。

> 這是社群專案，與 Sony 官方無關。

<p align="center">
  <img src="assets/openinzone-live.png" alt="OpenINZONE Live 畫面" width="48%" />
  <img src="assets/openinzone-settings.png" alt="OpenINZONE Settings 畫面" width="48%" />
</p>

## 功能

- **OpenINZONE 桌面介面**：
  - INZONE Buds（左耳、右耳、充電盒）與耳罩式耳機的圓形電量環與充電狀態圖示。
  - 2x2 主動降噪模式卡片（`降噪` / `環境音` / `自訂` / `關閉`）、環境音強度與人聲聚焦。
  - 即時音量、麥克風、側音與遊戲/語音混音調整；支援 EQ、空間音效、藍牙與觸控自訂。
  - 支援 **繁體中文**、**English**、**Polski** 介面與系統列提示。
- **系統列、開機自啟與休眠喚醒同步**：
  - 原生 D-Bus `StatusNotifierItem` 系統列與電量 tooltip，並在系統從休眠喚醒（`PrepareForSleep`）及重新開啟視窗時自動刷新電量。
  - 支援設定「關閉視窗時縮小到系統列」與「登入時自動啟動」（`~/.config/autostart/openinzone.desktop`，使用 `--tray` 啟動）。
- **電量通知（可忽略勿擾模式）**：
  - 在電量降至 50%、25%、10% 時發送系統通知（不含充電盒）。
  - 支援「忽略勿擾模式強制通知」（預設開啟），透過 D-Bus `Urgency=Critical` 確保勿擾模式下仍能看見低電量提示。
- **KDE Plasma 6 小工具（`io.github.Arkanista.OpenINZONE`）**：
  - 支援面板精簡顯示電量與 ANC 狀態、彈出視窗即時切換 ANC，並透過 `$XDG_RUNTIME_DIR/openinzone-status.json`、`openinzone.sock`、`openinzone --status-json` 及 `/sys/class/power_supply/inzone_battery_*` 讀取狀態。
- **多發行版打包與 CI 發布**：
  - 自動建置 Arch `.pkg.tar.zst`（主程式 + DKMS）、Fedora `.rpm`、Ubuntu / Mint / Debian 13 `.deb`、AppImage、Flatpak 與 `.plasmoid`。

## 支援硬體

目前實測：

- **INZONE Buds / GTW**（`054c:0ec2`）
- **INZONE H9 / H7 USB VCOM 模式**：`054c:0e53`、`054c:0e4c`、`054c:0e61`

程式內也包含其他 INZONE 耳機、滑鼠（`Mouse-A`）與鍵盤（`KBD-H75`）PID 對應；DKMS 模組會刻意排除 Bootloader PID。

## 安裝

各發行版安裝包會自動發佈在 [GitHub Releases](https://github.com/Arkanista/OpenINZONE/releases)。

### Arch Linux

```bash
cd packaging/arch
makepkg -si
# 可選：安裝 DKMS 電量模組（UPower 整合）
makepkg -si -p PKGBUILD.dkms
sudo modprobe hid_inzone_battery
```

### Debian 13 / Ubuntu / Linux Mint / Fedora / AppImage / Flatpak

- **Ubuntu / Mint / Debian 13**：`sudo apt install ./openinzone_*_amd64.deb`
- **Fedora**：`sudo dnf install ./openinzone-*.x86_64.rpm`
- **AppImage**：`chmod +x OpenINZONE-*-x86_64.AppImage && ./OpenINZONE-*-x86_64.AppImage`
- **Flatpak**：`flatpak install --user OpenINZONE-*-x86_64.flatpak`
- **KDE Plasma 6 小工具**：`kpackagetool6 -t Plasma/Applet --install OpenINZONE-*-plasma6.plasmoid`

## 從原始碼建置與 CLI

```bash
npm --prefix frontend ci
npm --prefix frontend run check
npm --prefix frontend run build
go test -count=1 ./...
go build -tags production -trimpath -buildvcs=false -ldflags="-w -s" -o bin/openinzone
```

`openinzone` 指令參數與 `inzone-cli`：

```bash
openinzone --tray
openinzone --status-json
openinzone --set-anc anc
go run ./cmd/inzone-cli list
go run ./cmd/inzone-cli info 0
```

## 授權

Userspace 應用程式、KDE 小工具與打包腳本採用 MIT License，詳見 [LICENSE](LICENSE)。  
`kernel/hid-inzone-battery-dkms/` 內的 DKMS 模組採用 `GPL-2.0-only`。
