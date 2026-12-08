//go:build linux

package main

import (
	"os"
	"strings"
)

type trayStrings struct {
	readingStatus       string
	readingTooltip      string
	noDeviceTitle       string
	noDeviceDesc        string
	noDeviceMenu        string
	leftShort           string
	rightShort          string
	caseShort           string
	leftLabel           string
	rightLabel          string
	caseLabel           string
	batteryLabel        string
	sleepingDesc        string
	sleepingShort       string
	cachedNote          string
	noReadShort         string
	noHeadsetReplyDesc  string
	toggleWindowLabel   string
	refreshBatteryLabel string
	githubRepoLabel     string
	quitLabel           string
}

func detectTrayStrings() trayStrings {
	locale := ""
	for _, env := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := strings.TrimSpace(os.Getenv(env)); v != "" {
			locale = strings.ToLower(v)
			break
		}
	}
	switch {
	case strings.HasPrefix(locale, "pl"):
		return trayStrings{
			readingStatus:       "Bateria: odczytywanie...",
			readingTooltip:      "Odczytywanie stanu baterii...",
			noDeviceTitle:       "OpenINZONE — brak urządzenia",
			noDeviceDesc:        "Nie wykryto podłączonych słuchawek INZONE.",
			noDeviceMenu:        "Brak podłączonego urządzenia",
			leftShort:           "L",
			rightShort:          "P",
			caseShort:           "Etui",
			leftLabel:           "Lewa",
			rightLabel:          "Prawa",
			caseLabel:           "Etui",
			batteryLabel:        "Bateria",
			sleepingDesc:        "Słuchawki uśpione lub poza zasięgiem dongla.",
			sleepingShort:       "brak odczytu (uśpione)",
			cachedNote:          "\n(ostatni znany odczyt z jądra)",
			noReadShort:         "brak odczytu",
			noHeadsetReplyDesc:  "Brak odpowiedzi baterii z urządzenia.",
			toggleWindowLabel:   "Pokaż / Ukryj okno",
			refreshBatteryLabel: "Odśwież baterię",
			githubRepoLabel:     "Repozytorium GitHub",
			quitLabel:           "Zakończ",
		}
	case strings.HasPrefix(locale, "zh"):
		return trayStrings{
			readingStatus:       "電量：讀取中...",
			readingTooltip:      "正在讀取電池狀態...",
			noDeviceTitle:       "OpenINZONE — 未連接裝置",
			noDeviceDesc:        "未偵測到支援的 INZONE 裝置。",
			noDeviceMenu:        "未連接裝置",
			leftShort:           "L",
			rightShort:          "R",
			caseShort:           "充電盒",
			leftLabel:           "左耳",
			rightLabel:          "右耳",
			caseLabel:           "充電盒",
			batteryLabel:        "電量",
			sleepingDesc:        "耳機已休眠或不在接收器範圍內。",
			sleepingShort:       "無法讀取（休眠中）",
			cachedNote:          "\n（核心快取的最後讀值）",
			noReadShort:         "無法讀取",
			noHeadsetReplyDesc:  "裝置未回傳電量資訊。",
			toggleWindowLabel:   "顯示 / 隱藏視窗",
			refreshBatteryLabel: "重新讀取電量",
			githubRepoLabel:     "GitHub 儲存庫",
			quitLabel:           "結束",
		}
	default:
		return trayStrings{
			readingStatus:       "Battery: reading...",
			readingTooltip:      "Reading battery status...",
			noDeviceTitle:       "OpenINZONE — no device",
			noDeviceDesc:        "No connected Sony INZONE device detected.",
			noDeviceMenu:        "No connected device",
			leftShort:           "L",
			rightShort:          "R",
			caseShort:           "Case",
			leftLabel:           "Left",
			rightLabel:          "Right",
			caseLabel:           "Case",
			batteryLabel:        "Battery",
			sleepingDesc:        "Earbuds are sleeping or out of dongle range.",
			sleepingShort:       "unavailable (sleeping)",
			cachedNote:          "\n(last known kernel reading)",
			noReadShort:         "unavailable",
			noHeadsetReplyDesc:  "No battery response from device.",
			toggleWindowLabel:   "Show / Hide window",
			refreshBatteryLabel: "Refresh battery",
			githubRepoLabel:     "GitHub Repository",
			quitLabel:           "Quit",
		}
	}
}
