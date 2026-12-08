.pragma library

var STRINGS = {
    en: {
        status_connected: "Connected",
        status_in_case: "In case / Standby",
        status_hid_open: "USB HID Open",
        status_disconnected: "Disconnected",
        status_permission_denied: "HID Permission Denied",
        status_demo: "Preview Mode (Demo)",

        short_left: "L",
        short_right: "R",
        short_case: "C",
        left_earbud: "Left Earbud",
        right_earbud: "Right Earbud",
        charging_case: "Charging Case",
        headset: "Headset",
        batt_in_case: "In case",
        batt_no_reading: "No reading",
        batt_connected: "Connected",
        batt_charging: "Charging",

        section_battery: "Battery Status",
        section_anc: "Noise Control (ANC)",
        section_audio: "Headset Audio",
        section_device: "Device Info",

        anc_anc: "Noise Canceling",
        anc_ambient: "Ambient",
        anc_custom: "Custom",
        anc_off: "Off",
        anc_unknown: "Unknown",
        anc_short_anc: "ANC",
        anc_short_ambient: "Amb",
        anc_short_custom: "Cust",
        anc_short_off: "Off",
        anc_short_unknown: "--",

        audio_output: "Volume",
        audio_mic: "Microphone",
        audio_muted: "Muted",
        audio_unavailable: "Audio levels unavailable",

        info_pid: "USB PID",
        info_firmware: "Firmware",
        info_hidraw: "HID Path",
        info_source: "Source",
        source_app: "OpenINZONE App",
        source_probe: "Direct Probe",
        source_sysfs: "Kernel sysfs",
        source_none: "Idle",
        last_updated: "Updated",
        never: "--",

        btn_refresh: "Refresh",
        btn_open_app: "Open OpenINZONE",
        hint_disconnected: "Connect a compatible Sony INZONE USB device or open OpenINZONE.",
        hint_permission: "USB-HID permission denied. Open OpenINZONE and click Repair udev permissions.",

        cfg_section_panel: "Panel Display (Compact)",
        cfg_panel_icon: "OpenINZONE icon",
        cfg_panel_left: "Left earbud / headset battery",
        cfg_panel_right: "Right earbud battery",
        cfg_panel_case: "Charging case battery",
        cfg_panel_status: "Connection status badge",
        cfg_panel_anc: "Active ANC mode",
        cfg_panel_device: "Device name",
        cfg_panel_volume: "Headset volume",

        cfg_section_popup: "Popup Details",
        cfg_popup_status: "Connection status badge",
        cfg_popup_left: "Left earbud / headset battery card",
        cfg_popup_right: "Right earbud battery card",
        cfg_popup_case: "Charging case battery card",
        cfg_popup_anc: "Noise Control (ANC) switcher",
        cfg_popup_audio: "Headphone & microphone levels",
        cfg_popup_device: "Device info (PID, firmware, HID path)",
        cfg_popup_updated: "Last updated timestamp",

        cfg_section_general: "General & Polling",
        cfg_poll_interval: "Refresh interval (seconds)",
        cfg_allow_probe: "Read HID / sysfs directly when OpenINZONE window is closed",
        cfg_language: "Widget language",
        lang_auto: "System default",
        lang_en: "English",
        lang_pl: "Polski"
    },
    pl: {
        status_connected: "Połączono",
        status_in_case: "W etui / Czuwanie",
        status_hid_open: "USB HID otwarty",
        status_disconnected: "Rozłączono",
        status_permission_denied: "Brak uprawnień HID",
        status_demo: "Tryb podglądu (Demo)",

        short_left: "L",
        short_right: "P",
        short_case: "E",
        left_earbud: "Lewa słuchawka",
        right_earbud: "Prawa słuchawka",
        charging_case: "Etui ładujące",
        headset: "Słuchawki",
        batt_in_case: "W etui",
        batt_no_reading: "Brak odczytu",
        batt_connected: "Połączono",
        batt_charging: "Ładowanie",

        section_battery: "Stan baterii",
        section_anc: "Redukcja hałasu (ANC)",
        section_audio: "Poziomy audio",
        section_device: "Informacje o urządzeniu",

        anc_anc: "ANC",
        anc_ambient: "Ambient",
        anc_custom: "Własny",
        anc_off: "Wyłączone",
        anc_unknown: "Nieznany",
        anc_short_anc: "ANC",
        anc_short_ambient: "Amb",
        anc_short_custom: "Włas",
        anc_short_off: "Off",
        anc_short_unknown: "--",

        audio_output: "Głośność",
        audio_mic: "Mikrofon",
        audio_muted: "Wycisz.",
        audio_unavailable: "Brak odczytu głośności",

        info_pid: "USB PID",
        info_firmware: "Firmware",
        info_hidraw: "Ścieżka HID",
        info_source: "Źródło",
        source_app: "Aplikacja OpenINZONE",
        source_probe: "Bezpośredni odczyt",
        source_sysfs: "Sterownik jądra (sysfs)",
        source_none: "Bezczynny",
        last_updated: "Aktualizacja",
        never: "--",

        btn_refresh: "Odśwież",
        btn_open_app: "Otwórz OpenINZONE",
        hint_disconnected: "Podłącz kompatybilne urządzenie Sony INZONE lub otwórz OpenINZONE.",
        hint_permission: "Brak uprawnień USB-HID. Otwórz OpenINZONE i napraw uprawnienia udev.",

        cfg_section_panel: "Wyświetlanie na panelu",
        cfg_panel_icon: "Ikona OpenINZONE",
        cfg_panel_left: "Bateria lewej słuchawki / słuchawek",
        cfg_panel_right: "Bateria prawej słuchawki",
        cfg_panel_case: "Bateria etui ładującego",
        cfg_panel_status: "Status połączenia",
        cfg_panel_anc: "Aktywny tryb ANC",
        cfg_panel_device: "Nazwa urządzenia",
        cfg_panel_volume: "Głośność słuchawek",

        cfg_section_popup: "Szczegóły w oknie",
        cfg_popup_status: "Status połączenia",
        cfg_popup_left: "Karta lewej słuchawki / słuchawek",
        cfg_popup_right: "Karta prawej słuchawki",
        cfg_popup_case: "Karta baterii etui",
        cfg_popup_anc: "Sterowanie trybem ANC",
        cfg_popup_audio: "Poziomy słuchawek i mikrofonu",
        cfg_popup_device: "Informacje o urządzeniu (PID, firmware, HID)",
        cfg_popup_updated: "Czas ostatniej aktualizacji",

        cfg_section_general: "Ogólne i odświeżanie",
        cfg_poll_interval: "Interwał odświeżania (sekundy)",
        cfg_allow_probe: "Odczytuj HID / sysfs bezpośrednio, gdy OpenINZONE jest zamknięte",
        cfg_language: "Język widżetu",
        lang_auto: "Domyślny systemu",
        lang_en: "English",
        lang_pl: "Polski"
    }
};

function resolveLang(setting, localeName) {
    if (setting === "pl" || setting === "en") {
        return setting;
    }
    var loc = (localeName || "").toLowerCase();
    if (loc.indexOf("pl") === 0) {
        return "pl";
    }
    return "en";
}

function tr(lang, key) {
    var table = STRINGS[lang] || STRINGS.en;
    if (table[key] !== undefined) {
        return table[key];
    }
    if (STRINGS.en[key] !== undefined) {
        return STRINGS.en[key];
    }
    return key;
}
