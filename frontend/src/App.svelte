<script lang="ts">
  import { onMount } from 'svelte';
  import { Service } from '../bindings/github.com/patyhank/linzone-hub/internal/app/index.js';
  import { NotificationService } from '../bindings/github.com/wailsapp/wails/v3/pkg/services/notifications/index.js';

  type DeviceSummary = { index: number; path: string; model: string; product: string; manufacturer: string; serial: string; vendorId: number; productId: number; usagePage: number; usage: number; interface: number; kind: 'headset' | 'buds' | 'mouse' | 'keyboard' | string; isBuds: boolean };
  type BatteryCell = { percent: number; status: number };
  type VolumeState = { mute: number; raw: number; percent: number };
  type AmbientState = { mode: number; ambientRaw: number; ambientPercent: number; voiceFocus: boolean };
  type MouseButtonState = { buttonIndex: number; typeDef: number; keyType: number; keyCode1: number; keyCode2: number };
  type MouseState = { currentProfile: number; dpi: number; reportRateHz: number; lodLevel: number; sensorSnap: boolean; motionSync: boolean; ledBrightness: number; ledRed: number; ledGreen: number; ledBlue: number; rfStatus: number; buttons: MouseButtonState[] };
  type SimpleState = { eventId: number; value?: number | null; raw: number[] };
  type DeviceState = {
    device: DeviceSummary;
    battery: { headset?: BatteryCell | null; left?: BatteryCell | null; right?: BatteryCell | null; case?: BatteryCell | null };
    headphoneVolume?: VolumeState | null; micVolume?: VolumeState | null; ambient?: AmbientState | null; mouse?: MouseState | null; gameChatMix?: SimpleState | null; sidetone?: VolumeState | null;
    surround?: SimpleState | null; btStatus?: SimpleState | null; btSoundQuality?: SimpleState | null; btStartupMode?: SimpleState | null; autoPowerOff?: SimpleState | null; ncStartupMode?: SimpleState | null; connectionMode?: SimpleState | null; assignable?: SimpleState | null;
    warnings: string[];
  };
  type Profile = { id: number; name: string; preset: string; axis: string; eq: number[]; controls: Record<string, number | boolean> };
  type ModelIconMap = { products?: Record<string, { marketing_name: string; icon_file: string }>; pid_map?: Record<string, string> };

  const eqBands = ['31.5', '63', '125', '250', '500', '1k', '2k', '4k', '8k', '16k'];
  const eqPresets = ['FLAT', 'BASS BOOST', 'MUSIC / VIDEO', 'FPS', 'CUSTOM'];
  const eqAxes = ['STANDARD', 'IMMERSION', 'VICTORY'];
  const notificationLanguage = navigator.language.toLowerCase().startsWith('pl') ? 'pl' : navigator.language.toLowerCase().startsWith('zh') ? 'zh' : 'en';
  const notificationText = {
    en: { settings: 'Settings', notifications: 'Notifications', desktop: 'Desktop', title: 'Low headset battery', left: 'Left earbud', right: 'Right earbud', headset: 'Headset', remaining: 'battery remaining', option: 'Low-battery notifications', description: 'Notify when a headset or either earbud reaches 50%, 25%, or 10% battery. Uses Freedesktop Notifications (KDE Plasma and other compatible Linux desktops); the charging case is excluded.' },
    pl: { settings: 'Ustawienia', notifications: 'Powiadomienia', desktop: 'Pulpit', title: 'Niski poziom baterii słuchawek', left: 'Lewa słuchawka', right: 'Prawa słuchawka', headset: 'Słuchawki', remaining: 'baterii pozostało', option: 'Powiadomienia o niskim poziomie baterii', description: 'Powiadamiaj, gdy bateria słuchawek lub którejkolwiek słuchawki dousznej osiągnie 50%, 25% lub 10%. Wykorzystuje Freedesktop Notifications (KDE Plasma i inne zgodne środowiska Linux); etui ładujące jest pomijane.' },
    zh: { settings: '設定', notifications: '通知', desktop: '桌面', title: '耳機電量偏低', left: '左耳', right: '右耳', headset: '耳機', remaining: '電量剩餘', option: '低電量通知', description: '耳機或左右耳電量達到 50%、25% 或 10% 時發送通知。使用 Freedesktop Notifications（KDE Plasma 與其他相容的 Linux 桌面環境）；不包含充電盒。' },
  }[notificationLanguage];
  const tabs = [
    { id: 'Live', label: 'Na żywo' },
    { id: 'Profiles', label: 'Profile' },
    { id: 'Bluetooth', label: 'Bluetooth' },
    { id: 'Buttons', label: 'Przyciski' },
    { id: 'Spatial', label: 'Przestrzenny' },
    { id: 'Settings', label: notificationText.settings },
  ] as const;
  const touchActions = [
    ['Wyciszenie mikrofonu', 1], ['Głośniej', 2], ['Ciszej', 3], ['ANC / Ambient / Wył.', 4], ['Gra głośniej', 5], ['Czat głośniej', 6], ['Odtwarzaj / Pauza', 7], ['Poprzedni utwór', 8], ['Następny utwór', 9], ['Szybka uwaga', 10], ['Brak funkcji', 255],
  ];
  const autoPower = [0, 5, 15, 30, 60, 180];
  const reportRates = [500, 1000, 2000, 4000, 8000];
  const mouseButtons = [[1, 'Lewy'], [2, 'Prawy'], [3, 'Środkowy'], [4, 'Boczny 1'], [5, 'Boczny 2']];
  const mouseTypeDefs = [[255, 'Domyślny'], [0, 'Wyłączony'], [64, 'Zmień mapowanie']];
  const mouseKeyTypes = [[255, 'Pusty'], [0, 'Mysz'], [1, 'Klawiatura'], [2, 'Media']];
  const mousePresets = [
    { label: 'Default', name: 'Domyślny', typeDef: 255, keyType: 255, keyCode1: 0, keyCode2: 0 },
    { label: 'Off', name: 'Wyłączony', typeDef: 0, keyType: 255, keyCode1: 0, keyCode2: 0 },
    { label: 'Mouse Left', name: 'Lewy przycisk myszy', typeDef: 64, keyType: 0, keyCode1: 1, keyCode2: 0 },
    { label: 'Mouse Right', name: 'Prawy przycisk myszy', typeDef: 64, keyType: 0, keyCode1: 2, keyCode2: 0 },
    { label: 'Mouse Middle', name: 'Środkowy przycisk myszy', typeDef: 64, keyType: 0, keyCode1: 3, keyCode2: 0 },
    { label: 'Mouse Button 4', name: 'Przycisk myszy 4', typeDef: 64, keyType: 0, keyCode1: 4, keyCode2: 0 },
    { label: 'Mouse Button 5', name: 'Przycisk myszy 5', typeDef: 64, keyType: 0, keyCode1: 5, keyCode2: 0 },
    { label: 'Play / Pause', name: 'Odtwarzaj / Pauza', typeDef: 64, keyType: 2, keyCode1: 0xCD, keyCode2: 0 },
    { label: 'Previous Track', name: 'Poprzedni utwór', typeDef: 64, keyType: 2, keyCode1: 0xB6, keyCode2: 0 },
    { label: 'Next Track', name: 'Następny utwór', typeDef: 64, keyType: 2, keyCode1: 0xB5, keyCode2: 0 },
    { label: 'Mute', name: 'Wycisz', typeDef: 64, keyType: 2, keyCode1: 0xE2, keyCode2: 0 },
    { label: 'Volume Down', name: 'Ciszej', typeDef: 64, keyType: 2, keyCode1: 0xEA, keyCode2: 0 },
    { label: 'Volume Up', name: 'Głośniej', typeDef: 64, keyType: 2, keyCode1: 0xE9, keyCode2: 0 },
  ];

  let devices: DeviceSummary[] = $state([]);
  let selectedIndex = $state(0);
  let deviceState: DeviceState | null = $state(null);
  let modelMap: ModelIconMap = $state({});
  let activeTab: (typeof tabs)[number]['id'] = $state('Live');
  let loading = $state(false);
  let message = $state('Gotowe');
  let error = $state('');

  let headphoneVolume = $state(50), micVolume = $state(50), sidetone = $state(20), gameChatMix = $state(50);
  let ambientMode = $state(2), ambientLevel = $state(50), voiceFocus = $state(false);
  let surroundEnabled = $state(false), ncStartupMode = $state(0), btQuality = $state(0), btStartup = $state(0), autoPowerOff = $state(30), connectionMode = $state(0), incomingPermission = $state(true);
  let assignSlot = $state(0), assignAction = $state(1);
  let mouseProfile = $state(1), mouseDpi = $state(800), mouseReportRate = $state(1000), mouseLod = $state(1), mouseBrightness = $state(128), mouseRed = $state(255), mouseGreen = $state(255), mouseBlue = $state(255), mouseMotionSync = $state(false), mouseSensorSnap = $state(false);
  let mouseButtonIndex = $state(4), mouseButtonTypeDef = $state(255), mouseButtonKeyType = $state(255), mouseButtonKeyCode1 = $state(0), mouseButtonKeyCode2 = $state(0), mouseButtonPreset = $state('Default');
  let profileName = $state('Domyślny profil słuchawek'), selectedPreset = $state('FLAT'), selectedAxis = $state('STANDARD'), eqValues = $state(eqBands.map(() => 0));
  let profiles: Profile[] = $state([{ id: 1, name: 'Domyślny profil słuchawek', preset: 'FLAT', axis: 'STANDARD', eq: eqBands.map(() => 0), controls: {} }]);
  let batteryNotificationsEnabled = $state(localStorage.getItem('linzone.battery-notifications') !== 'false');
  let batteryObservations: Record<string, number> = loadBatteryObservations();
  let batteryPollInProgress = false;
  let liveTimers: Record<string, number> = {};
  let stateRequestId = 0;

  function hex(value: number): string { return `0x${value.toString(16).toUpperCase().padStart(4, '0')}`; }
  function batteryText(cell?: BatteryCell | null): string {
    if (!cell) return 'N/A';
    return cell.status === 1 ? `${cell.percent}%⚡` : `${cell.percent}%`;
  }
  function percentText(value?: number | null): string { return value === undefined || value === null ? 'N/A' : `${value}%`; }
  function stateText(state?: SimpleState | null): string { return state?.value === undefined || state?.value === null ? 'N/A' : String(state.value); }
  function activeDevice(): DeviceSummary | null { return devices.find((d) => d.index === selectedIndex) ?? null; }
  function isMouseDevice(device?: DeviceSummary | null): boolean { return device?.kind === 'mouse'; }
  function mouseButtonName(index: number): string { return mouseButtons.find(([value]) => value === index)?.[1] as string ?? `Przycisk ${index}`; }
  function mouseTypeDefText(value: number): string { return mouseTypeDefs.find(([id]) => id === value)?.[1] as string ?? `0x${value.toString(16).toUpperCase().padStart(2, '0')}`; }
  function mouseKeyTypeText(value: number): string { return mouseKeyTypes.find(([id]) => id === value)?.[1] as string ?? `0x${value.toString(16).toUpperCase().padStart(2, '0')}`; }
  function mouseKeyText(button: MouseButtonState): string { return `${mouseKeyTypeText(button.keyType)} ${button.keyCode1}/${button.keyCode2}`; }
  function hasPermissionWarning(state?: DeviceState | null): boolean {
    return Boolean(state?.warnings?.some((warning) => /permission|denied|拒絕|權限|hidraw/i.test(warning)));
  }
  function batterySummary(state?: DeviceState | null): string {
    if (!state) return 'Bateria N/A';
    if (state.device.isBuds) return `L ${batteryText(state.battery.left)} · P ${batteryText(state.battery.right)} · Etui ${batteryText(state.battery.case)}`;
    return `Bateria ${batteryText(state.battery.headset)}`;
  }
  function clampPercent(value: number): number { return Math.max(0, Math.min(100, Number(value) || 0)); }
  function headphoneVolumeMax(): number { return activeDevice()?.isBuds ? 30 : 100; }
  function headphoneVolumeUnit(): string { return activeDevice()?.isBuds ? ' / 30' : '%'; }
  function clampHeadphoneVolume(value: number): number { return Math.max(0, Math.min(headphoneVolumeMax(), Number(value) || 0)); }

  function loadBatteryObservations(): Record<string, number> {
    try {
      const saved = JSON.parse(localStorage.getItem('linzone.battery-observations.v1') ?? '{}') as Record<string, unknown>;
      return Object.fromEntries(Object.entries(saved).filter(([, value]) => typeof value === 'number' && Number.isInteger(value) && value >= 0 && value <= 100)) as Record<string, number>;
    } catch {
      return {};
    }
  }

  function batteryThreshold(percent: number): number | null {
    if (percent <= 10) return 10;
    if (percent <= 25) return 25;
    if (percent <= 50) return 50;
    return null;
  }

  async function checkBatteryNotifications() {
    if (batteryPollInProgress || !batteryNotificationsEnabled) return;
    batteryPollInProgress = true;
    try {
      const connectedDevices = await Service.ListDevices();
      for (const device of connectedDevices) {
        if (!device.isBuds && device.kind !== 'headset') continue;
        try {
          const state = await Service.GetDeviceState(device.index);
          if (!state) continue;

          const cells = device.isBuds
            ? [['left', notificationText.left, state.battery.left], ['right', notificationText.right, state.battery.right]] as const
            : [['headset', notificationText.headset, state.battery.headset]] as const;
          for (const [side, label, cell] of cells) {
            if (!cell || cell.percent < 0 || cell.percent > 100) continue;
            const observationKey = `${device.serial || device.path}:${side}`;
            const previousPercent = batteryObservations[observationKey];
            const threshold = batteryThreshold(cell.percent);
            if (threshold !== null && (previousPercent === undefined || previousPercent > threshold)) {
              await NotificationService.SendNotification({
                id: `battery-${observationKey}-${threshold}`,
                title: `${notificationText.title}: ${device.model}`,
                subtitle: '',
                body: `${label}: ${cell.percent}% ${notificationText.remaining}`,
                categoryId: '',
                data: {},
              });
            }
            batteryObservations[observationKey] = cell.percent;
          }
        } catch (err) {
          error = `Battery notification check failed for ${device.model}: ${String(err)}`;
        }
      }
      localStorage.setItem('linzone.battery-observations.v1', JSON.stringify(batteryObservations));
    } catch (err) {
      error = `Battery notification check failed: ${String(err)}`;
    } finally {
      batteryPollInProgress = false;
    }
  }

  function deviceIcon(device: DeviceSummary): string {
    const pidKey = `0x${device.productId.toString(16).toUpperCase().padStart(4, '0')}`;
    const modelKey = modelMap.pid_map?.[pidKey] ?? modelMap.pid_map?.[pidKey.toLowerCase()];
    const iconFile = modelKey ? modelMap.products?.[modelKey]?.icon_file : undefined;
    const fallback = device.kind === 'mouse' ? 'raw/resources/menu_mouse.png' : device.kind === 'keyboard' ? 'raw/resources/menu_keybord.png' : device.isBuds ? 'raw/resources/menu_buds.png' : 'raw/resources/menu_headset.png';
    return `/inzone-assets/${iconFile ?? fallback}`;
  }

  function syncControls(next: DeviceState | null) {
    if (!next) return;
    if (next.headphoneVolume) headphoneVolume = clampHeadphoneVolume(next.headphoneVolume.percent);
    if (next.micVolume) micVolume = clampPercent(next.micVolume.percent);
    if (next.sidetone) sidetone = clampPercent(next.sidetone.percent);
    if (next.gameChatMix?.value !== undefined && next.gameChatMix?.value !== null) gameChatMix = next.gameChatMix.value;
    if (next.ambient) { ambientMode = next.ambient.mode; ambientLevel = clampPercent(next.ambient.ambientPercent); voiceFocus = next.ambient.voiceFocus; }
    if (next.surround?.value !== undefined && next.surround?.value !== null) surroundEnabled = next.surround.value !== 0;
    if (next.ncStartupMode?.value !== undefined && next.ncStartupMode?.value !== null) ncStartupMode = next.ncStartupMode.value;
    if (next.btSoundQuality?.value !== undefined && next.btSoundQuality?.value !== null) btQuality = next.btSoundQuality.value;
    if (next.btStartupMode?.value !== undefined && next.btStartupMode?.value !== null) btStartup = next.btStartupMode.value;
    if (next.autoPowerOff?.value !== undefined && next.autoPowerOff?.value !== null) autoPowerOff = next.autoPowerOff.value;
    if (next.connectionMode?.value !== undefined && next.connectionMode?.value !== null) connectionMode = next.connectionMode.value;
    if (next.mouse) {
      if (next.mouse.currentProfile) mouseProfile = next.mouse.currentProfile;
      if (next.mouse.dpi) mouseDpi = next.mouse.dpi;
      if (next.mouse.reportRateHz) mouseReportRate = next.mouse.reportRateHz;
      mouseLod = next.mouse.lodLevel;
      mouseBrightness = next.mouse.ledBrightness;
      mouseRed = next.mouse.ledRed;
      mouseGreen = next.mouse.ledGreen;
      mouseBlue = next.mouse.ledBlue;
      mouseMotionSync = next.mouse.motionSync;
      mouseSensorSnap = next.mouse.sensorSnap;
      syncMouseButtonEditor(next.mouse.buttons?.[0]);
    }
  }

  function syncMouseButtonEditor(button?: MouseButtonState) {
    if (!button) return;
    mouseButtonIndex = button.buttonIndex;
    mouseButtonTypeDef = button.typeDef;
    mouseButtonKeyType = button.keyType;
    mouseButtonKeyCode1 = button.keyCode1;
    mouseButtonKeyCode2 = button.keyCode2;
    mouseButtonPreset = 'Custom';
  }

  function resetLiveControls() {
    for (const key of Object.keys(liveTimers)) window.clearTimeout(liveTimers[key]);
    liveTimers = {};
    deviceState = null;
    headphoneVolume = 0; micVolume = 0; sidetone = 0; gameChatMix = 50;
    ambientMode = 0; ambientLevel = 0; voiceFocus = false;
    surroundEnabled = false; ncStartupMode = 0; btQuality = 0; btStartup = 0; autoPowerOff = 30; connectionMode = 0;
    mouseProfile = 1; mouseDpi = 800; mouseReportRate = 1000; mouseLod = 1; mouseBrightness = 128; mouseRed = 255; mouseGreen = 255; mouseBlue = 255; mouseMotionSync = false; mouseSensorSnap = false;
    mouseButtonIndex = 4; mouseButtonTypeDef = 255; mouseButtonKeyType = 255; mouseButtonKeyCode1 = 0; mouseButtonKeyCode2 = 0; mouseButtonPreset = 'Default';
  }

  async function selectDevice(index: number) {
    if (selectedIndex === index && deviceState) return;
    selectedIndex = index;
    resetLiveControls();
    message = 'Odczytywanie stanu urządzenia...';
    await refreshState();
  }

  async function refreshDevices() {
    loading = true; error = '';
    try {
      devices = await Service.ListDevices();
      if (!devices.length) { deviceState = null; message = 'Nie wykryto obsługiwanych urządzeń INZONE. Sprawdź uprawnienia USB/HID i reguły udev.'; return; }
      if (!devices.some((d) => d.index === selectedIndex)) selectedIndex = devices[0].index;
      await refreshState();
    } catch (err) { error = String(err); } finally { loading = false; }
  }

  async function refreshState(silent = false) {
    if (!devices.length) return;
    const requestId = ++stateRequestId;
    if (!silent) {
      loading = true;
      error = '';
    }
    try {
      const nextState = await Service.GetDeviceState(selectedIndex);
      if (requestId !== stateRequestId) return;
      deviceState = nextState;
      if (!silent) {
        syncControls(nextState);
        message = `Odczytano: ${nextState?.device.model ?? 'urządzenie'}`;
      }
    } catch (err) {
      if (!silent) error = String(err);
    } finally {
      if (!silent) loading = false;
    }
  }

  async function applyControl(label: string, action: () => Promise<void>, refresh = true) {
    loading = true; error = '';
    try { await action(); message = `${label} — wysłano`; if (refresh) await refreshState(); } catch (err) { error = String(err); } finally { loading = false; }
  }

  async function repairUdevPermissions() {
    loading = true; error = ''; message = 'Oczekiwanie na autoryzację systemową do naprawy uprawnień udev...';
    try {
      await Service.RepairUdevPermissions();
      message = 'Uprawnienia udev zostały naprawione — odłącz i podłącz ponownie urządzenie lub zeskanuj.';
      await refreshDevices();
    } catch (err) {
      error = String(err);
    } finally {
      loading = false;
    }
  }

  function liveApply(key: string, label: string, action: () => Promise<void>) {
    window.clearTimeout(liveTimers[key]);
    liveTimers[key] = window.setTimeout(() => {
      void applyControl(label, action, false);
    }, 180);
  }

  function inputNumber(event: Event): number {
    return Number((event.currentTarget as HTMLInputElement).value);
  }

  function applyAmbientLive() {
    liveApply('ambient', 'Ambient/NC', () => Service.SetAmbient(selectedIndex, Number(ambientMode), Number(ambientLevel), voiceFocus));
  }

  function applySpatial() {
    void applyControl('Surround', () => Service.SetSurround(selectedIndex, surroundEnabled));
  }

  function applyMouseLEDLive() {
    liveApply('mouseLED', 'Mouse LED', () => Service.SetMouseLED(selectedIndex, Number(mouseBrightness), Number(mouseRed), Number(mouseGreen), Number(mouseBlue)));
  }

  function applyMousePreset(label: string) {
    mouseButtonPreset = label;
    const preset = mousePresets.find((item) => item.label === label);
    if (!preset) return;
    mouseButtonTypeDef = preset.typeDef;
    mouseButtonKeyType = preset.keyType;
    mouseButtonKeyCode1 = preset.keyCode1;
    mouseButtonKeyCode2 = preset.keyCode2;
  }

  function applyMouseButton() {
    void applyControl('Przycisk myszy', () => Service.SetMouseButton(selectedIndex, Number(mouseButtonIndex), Number(mouseButtonTypeDef), Number(mouseButtonKeyType), Number(mouseButtonKeyCode1), Number(mouseButtonKeyCode2)));
  }

  function saveProfile() {
    const controls = { headphoneVolume, micVolume, sidetone, gameChatMix, ambientMode, ambientLevel, voiceFocus, surroundEnabled, ncStartupMode, btQuality, btStartup, autoPowerOff, connectionMode, mouseProfile, mouseDpi, mouseReportRate, mouseLod, mouseBrightness, mouseRed, mouseGreen, mouseBlue, mouseMotionSync, mouseSensorSnap };
    const next = { id: Date.now(), name: profileName, preset: selectedPreset, axis: selectedAxis, eq: [...eqValues], controls };
    profiles = [next, ...profiles.filter((p) => p.name !== profileName)];
    localStorage.setItem('linzone.profiles', JSON.stringify(profiles));
    message = `Zapisano profil: ${profileName}`;
  }

  function loadProfile(profile: Profile) {
    profileName = profile.name; selectedPreset = profile.preset; selectedAxis = profile.axis; eqValues = [...profile.eq];
    headphoneVolume = Number(profile.controls.headphoneVolume ?? headphoneVolume);
    micVolume = Number(profile.controls.micVolume ?? micVolume);
    sidetone = Number(profile.controls.sidetone ?? sidetone);
    gameChatMix = Number(profile.controls.gameChatMix ?? gameChatMix);
    ambientMode = Number(profile.controls.ambientMode ?? ambientMode);
    ambientLevel = Number(profile.controls.ambientLevel ?? ambientLevel);
    voiceFocus = Boolean(profile.controls.voiceFocus ?? voiceFocus);
    surroundEnabled = Boolean(profile.controls.surroundEnabled ?? surroundEnabled);
    mouseProfile = Number(profile.controls.mouseProfile ?? mouseProfile);
    mouseDpi = Number(profile.controls.mouseDpi ?? mouseDpi);
    mouseReportRate = Number(profile.controls.mouseReportRate ?? mouseReportRate);
    mouseLod = Number(profile.controls.mouseLod ?? mouseLod);
    mouseBrightness = Number(profile.controls.mouseBrightness ?? mouseBrightness);
    mouseRed = Number(profile.controls.mouseRed ?? mouseRed);
    mouseGreen = Number(profile.controls.mouseGreen ?? mouseGreen);
    mouseBlue = Number(profile.controls.mouseBlue ?? mouseBlue);
    mouseMotionSync = Boolean(profile.controls.mouseMotionSync ?? mouseMotionSync);
    mouseSensorSnap = Boolean(profile.controls.mouseSensorSnap ?? mouseSensorSnap);
    message = `Wczytano profil: ${profile.name}`;
  }

  function exportProfiles() { message = JSON.stringify(profiles); }

  onMount(() => {
    fetch('/inzone-assets/model_icon_map.json').then((r) => r.json()).then((value) => (modelMap = value)).catch(() => undefined);
    const saved = localStorage.getItem('linzone.profiles');
    if (saved) profiles = JSON.parse(saved);
    void refreshDevices();

    const timer = window.setInterval(() => {
      if (devices.length > 0 && !loading && !document.hidden) {
        void refreshState(true);
      }
    }, 25000);
    return () => window.clearInterval(timer);
  });

  $effect(() => {
    if (!batteryNotificationsEnabled) return;
    const timer = window.setInterval(() => void checkBatteryNotifications(), 60_000);
    void checkBatteryNotifications();
    return () => window.clearInterval(timer);
  });
</script>

<main class="shell">
  <section class="topbar">
    <div class="brand"><img src="/inzone-assets/resources/app_notify_icon.png" alt="" /><div><h1>LINZONE Hub</h1><p>Nieoficjalny kontroler Linux dla urządzeń Sony INZONE</p></div></div>
    <div class="actions"><button class="primary" onclick={() => refreshDevices()} disabled={loading}>Skanuj ponownie</button><button onclick={() => refreshState(false)} disabled={loading || devices.length === 0}>Odśwież stan</button></div>
  </section>

  {#if error}<div class="banner error">{error}</div>{:else}<div class="banner">{message}</div>{/if}
  {#if hasPermissionWarning(deviceState)}
    <div class="banner warning">
      <span>Wykryto brak uprawnień do hidraw — część funkcji sterowania nie może otworzyć urządzenia.</span>
      <button onclick={repairUdevPermissions} disabled={loading}>Napraw uprawnienia udev</button>
    </div>
  {/if}

  <div class="layout">
    <aside class="sidebar">
      <div class="panel-title"><h2>Urządzenia</h2><span>{devices.length}</span></div>
      {#each devices as device}
        <button class:active={selectedIndex === device.index} class="device-card" onclick={() => selectDevice(device.index)}>
          <img src={deviceIcon(device)} alt="" /><span><strong>{device.model}</strong><small>{device.product || 'Urządzenie INZONE'}</small></span>
        </button>
      {:else}<p class="muted">Brak wykrytych urządzeń.</p>{/each}
      <div class="mini-status"><b>{activeDevice()?.model ?? 'Brak urządzenia'}</b><span>{batterySummary(deviceState)}</span></div>
    </aside>

    <section class="workspace">
      <nav class="tabs">{#each tabs as tab}<button class:active={activeTab === tab.id} onclick={() => (activeTab = tab.id)}>{tab.label}</button>{/each}</nav>

      {#if activeTab === 'Live'}
        <article class="panel hero-device">
          <img src={activeDevice() ? deviceIcon(activeDevice()!) : '/inzone-assets/raw/resources/menu_headset.png'} alt="" />
          <div><h2>{activeDevice()?.model ?? 'Urządzenie INZONE'}</h2><p>{deviceState?.device.product || 'Połączono'}</p></div>
          <div class="state-pills">
            <span>{batterySummary(deviceState)}</span>
            {#if isMouseDevice(activeDevice())}
              <span>Profil {deviceState?.mouse?.currentProfile || 'N/A'}</span><span>DPI {deviceState?.mouse?.dpi || 'N/A'}</span><span>{deviceState?.mouse?.reportRateHz || 'N/A'} Hz</span>
            {:else}
              <span>BT {stateText(deviceState?.btStatus)}</span><span>Mix {stateText(deviceState?.gameChatMix)}</span><span>Sidetone {percentText(deviceState?.sidetone?.percent)}</span>
            {/if}
          </div>
        </article>

        {#if isMouseDevice(activeDevice())}
          <article class="panel controls">
            <div class="panel-title"><h2>Sterowanie Mouse-A</h2><span>Protocol A</span></div>
            <div class="control-grid live-only">
              <label>Profil <b>{mouseProfile}</b><input type="range" min="1" max="4" step="1" bind:value={mouseProfile} oninput={(event) => { const value = inputNumber(event); mouseProfile = value; liveApply('mouseProfile', 'Profil myszy', () => Service.SetMouseProfile(selectedIndex, value)); }} /></label>
              <label>DPI <b>{mouseDpi}</b><input type="range" min="50" max="30000" step="50" bind:value={mouseDpi} oninput={(event) => { const value = inputNumber(event); mouseDpi = value; liveApply('mouseDPI', 'DPI myszy', () => Service.SetMouseDPI(selectedIndex, value)); }} /></label>
              <label>Częstotliwość (Polling rate) <select bind:value={mouseReportRate} onchange={() => applyControl('Częstotliwość raportowania', () => Service.SetMouseReportRate(selectedIndex, Number(mouseReportRate)))}>{#each reportRates as hz}<option value={hz}>{hz} Hz</option>{/each}</select></label>
              <label>LOD <select bind:value={mouseLod} onchange={() => applyControl('LOD myszy', () => Service.SetMouseLOD(selectedIndex, Number(mouseLod)))}><option value={0}>0.7 mm</option><option value={1}>1.0 mm</option><option value={2}>2.0 mm</option></select></label>
              <label>Jasność LED <b>{mouseBrightness}</b><input type="range" min="0" max="255" bind:value={mouseBrightness} oninput={(event) => { mouseBrightness = inputNumber(event); applyMouseLEDLive(); }} /></label>
              <label>Czerwony <b>{mouseRed}</b><input type="range" min="0" max="255" bind:value={mouseRed} oninput={(event) => { mouseRed = inputNumber(event); applyMouseLEDLive(); }} /></label>
              <label>Zielony <b>{mouseGreen}</b><input type="range" min="0" max="255" bind:value={mouseGreen} oninput={(event) => { mouseGreen = inputNumber(event); applyMouseLEDLive(); }} /></label>
              <label>Niebieski <b>{mouseBlue}</b><input type="range" min="0" max="255" bind:value={mouseBlue} oninput={(event) => { mouseBlue = inputNumber(event); applyMouseLEDLive(); }} /></label>
              <label class="check"><input type="checkbox" bind:checked={mouseMotionSync} onchange={() => applyControl('Motion Sync', () => Service.SetMouseMotionSync(selectedIndex, mouseMotionSync))} /> Motion Sync</label>
              <label class="check"><input type="checkbox" bind:checked={mouseSensorSnap} onchange={() => applyControl('Angle snapping', () => Service.SetMouseSensorSnap(selectedIndex, mouseSensorSnap))} /> Angle snapping</label>
            </div>
            <div class="button-row"><button class="primary" onclick={() => applyControl('Zapis profilu Mouse-A', () => Service.SaveMouseToProfile(selectedIndex))}>Zapisz profil w urządzeniu</button><button onclick={() => applyControl('Reset Mouse-A', () => Service.ResetMouseToDefault(selectedIndex))}>Przywróć domyślne</button></div>
          </article>
        {:else}
          <article class="panel controls">
            <div class="panel-title"><h2>Sterowanie dźwiękiem</h2><span>Na żywo</span></div>
            <div class="control-grid live-only">
              <label>Głośność słuchawek <b>{headphoneVolume}{headphoneVolumeUnit()}</b><input type="range" min="0" max={headphoneVolumeMax()} bind:value={headphoneVolume} oninput={(event) => { const value = inputNumber(event); headphoneVolume = value; liveApply('headphoneVolume', 'Głośność słuchawek', () => Service.SetHeadphoneVolume(selectedIndex, value)); }} /></label>
              <label>Głośność mikrofonu <b>{micVolume}%</b><input type="range" min="0" max="100" bind:value={micVolume} oninput={(event) => { const value = inputNumber(event); micVolume = value; liveApply('micVolume', 'Głośność mikrofonu', () => Service.SetMicVolume(selectedIndex, value)); }} /></label>
              <label>Sidetone (odsłuch) <b>{sidetone}%</b><input type="range" min="0" max="100" bind:value={sidetone} oninput={(event) => { const value = inputNumber(event); sidetone = value; liveApply('sidetone', 'Sidetone', () => Service.SetSidetone(selectedIndex, value)); }} /></label>
              <label>Balans Gra / Czat <b>{gameChatMix}%</b><input type="range" min="0" max="100" bind:value={gameChatMix} oninput={(event) => { const value = inputNumber(event); gameChatMix = value; liveApply('gameChatMix', 'Balans Gra / Czat', () => Service.SetGameChatMix(selectedIndex, value)); }} /></label>
            </div>
          </article>

          <article class="panel">
            <div class="panel-title"><h2>Redukcja hałasu / Ambient</h2><span>Dźwięk otoczenia</span></div>
            <div class="row four">
              <label>Tryb<select bind:value={ambientMode} onchange={applyAmbientLive}><option value={0}>Wyłączony</option><option value={1}>Redukcja hałasu (ANC)</option><option value={2}>Ambient (otoczenie)</option><option value={3}>Własny</option></select></label>
              <label>Poziom Ambient <b>{ambientLevel}%</b><input type="range" min="0" max="100" bind:value={ambientLevel} oninput={(event) => { ambientLevel = inputNumber(event); applyAmbientLive(); }} /></label>
              <label class="check"><input type="checkbox" bind:checked={voiceFocus} onchange={applyAmbientLive} /> Skupienie na głosie (Voice focus)</label>
            </div>
          </article>
        {/if}
      {/if}

      {#if activeTab === 'Profiles'}
        {#if isMouseDevice(activeDevice())}
          <article class="panel">
            <div class="panel-title"><h2>Profil Mouse-A</h2><span>Pamięć urządzenia</span></div>
            <div class="row three"><label>Aktywny profil<select bind:value={mouseProfile} onchange={() => applyControl('Profil myszy', () => Service.SetMouseProfile(selectedIndex, Number(mouseProfile)))}><option value={1}>Profil 1</option><option value={2}>Profil 2</option><option value={3}>Profil 3</option><option value={4}>Profil 4</option></select></label><button class="primary" onclick={() => applyControl('Zapis profilu Mouse-A', () => Service.SaveMouseToProfile(selectedIndex))}>Zapisz bieżące ustawienia</button><button onclick={() => applyControl('Reset Mouse-A', () => Service.ResetMouseToDefault(selectedIndex))}>Przywróć domyślne</button></div>
            <p class="muted">Zapis do profilu zapisuje bieżące DPI, częstotliwość raportowania, LOD, LED, Motion Sync, Angle snapping oraz mapowanie przycisków w pamięci myszy.</p>
          </article>
        {:else}
          <article class="panel">
            <div class="panel-title"><h2>Profile / 10-pasmowy EQ</h2><span>Ustawienia</span></div>
            <div class="row four"><input bind:value={profileName} aria-label="nazwa profilu" /><select bind:value={selectedPreset}>{#each eqPresets as preset}<option>{preset}</option>{/each}</select><select bind:value={selectedAxis}>{#each eqAxes as axis}<option>{axis}</option>{/each}</select><button class="primary" onclick={saveProfile}>Zapisz</button></div>
            <div class="eq-grid">{#each eqBands as band, index}<label><span>{band}Hz</span><input type="range" min="-10" max="10" bind:value={eqValues[index]} /><b>{eqValues[index]} dB</b></label>{/each}</div>
            <div class="profile-list">{#each profiles as profile}<button onclick={() => loadProfile(profile)}><strong>{profile.name}</strong><span>{profile.preset} · {profile.axis}</span></button>{/each}<button onclick={exportProfiles}>Eksportuj JSON</button></div>
          </article>
        {/if}
      {/if}

      {#if activeTab === 'Bluetooth'}
        {#if isMouseDevice(activeDevice())}
          <article class="panel"><div class="panel-title"><h2>Ustawienia Bluetooth</h2><span>Nie dotyczy</span></div><p class="muted">Mouse-A nie obsługuje ustawień Bluetooth ani audio — użyj zakładek Na żywo, Profile lub Przyciski.</p></article>
        {:else}
          <article class="panel">
            <div class="panel-title"><h2>Ustawienia Bluetooth</h2><span>Połączenie</span></div>
            <div class="row four">
              <label>Priorytet dźwięku<select bind:value={btQuality}><option value={0}>Standardowy</option><option value={1}>Jakość dźwięku</option><option value={2}>Stabilne połączenie</option></select></label>
              <label>BT przy starcie<select bind:value={btStartup}><option value={0}>Wyłączony</option><option value={1}>Ostatni stan</option><option value={2}>Włączony</option></select></label>
              <label>Automatyczne wyłączanie<select bind:value={autoPowerOff}>{#each autoPower as minutes}<option value={minutes}>{minutes === 0 ? 'Nigdy' : `${minutes} min`}</option>{/each}</select></label>
              <label>Tryb połączenia<select bind:value={connectionMode}><option value={0}>PC / USB</option><option value={1}>Bluetooth</option><option value={2}>Auto</option><option value={3}>Podwójny (Dual)</option></select></label>
            </div>
            <div class="button-row"><button onclick={() => applyControl('Jakość dźwięku BT', () => Service.SetBTSoundQuality(selectedIndex, btQuality))}>Zastosuj jakość</button><button onclick={() => applyControl('Start BT', () => Service.SetBTStartupMode(selectedIndex, btStartup))}>Zastosuj start BT</button><button onclick={() => applyControl('Auto-wyłączanie', () => Service.SetAutoPowerOff(selectedIndex, autoPowerOff))}>Zastosuj auto-wył.</button><button onclick={() => applyControl('Tryb połączenia', () => Service.SetConnectionDestinationMode(selectedIndex, connectionMode))}>Zastosuj tryb</button></div>
          </article>
        {/if}
      {/if}

      {#if activeTab === 'Buttons'}
        {#if isMouseDevice(activeDevice())}
          <article class="panel">
            <div class="panel-title"><h2>Przyciski Mouse-A</h2><span>Mapowanie 5 przycisków</span></div>
            <div class="profile-list">
              {#each deviceState?.mouse?.buttons ?? [] as button}
                <button onclick={() => syncMouseButtonEditor(button)}><strong>{mouseButtonName(button.buttonIndex)}</strong><span>{mouseTypeDefText(button.typeDef)} · {mouseKeyText(button)}</span></button>
              {:else}
                <p class="muted">Nie odczytano jeszcze mapowania przycisków — kliknij Odśwież stan.</p>
              {/each}
            </div>
            <div class="row four">
              <label>Przycisk<select bind:value={mouseButtonIndex}>{#each mouseButtons as button}<option value={button[0]}>{button[1]}</option>{/each}</select></label>
              <label>Preset<select bind:value={mouseButtonPreset} onchange={() => applyMousePreset(mouseButtonPreset)}>{#each mousePresets as preset}<option value={preset.label}>{preset.name}</option>{/each}<option value="Custom">Własny</option></select></label>
              <label>Typ<select bind:value={mouseButtonTypeDef}>{#each mouseTypeDefs as item}<option value={item[0]}>{item[1]}</option>{/each}</select></label>
              <label>Typ klawisza<select bind:value={mouseButtonKeyType}>{#each mouseKeyTypes as item}<option value={item[0]}>{item[1]}</option>{/each}</select></label>
            </div>
            <div class="row three"><label>Kod klawisza 1<input type="number" min="0" max="255" bind:value={mouseButtonKeyCode1} /></label><label>Kod klawisza 2 / modyfikator<input type="number" min="0" max="255" bind:value={mouseButtonKeyCode2} /></label><button class="primary" onclick={applyMouseButton}>Zastosuj przycisk</button></div>
            <p class="muted">Dla klawiatury ustaw Typ klawisza=Klawiatura, Kod klawisza 1=HID keycode, Kod klawisza 2=maska modyfikatora (LCtrl=1, LShift=2, LAlt=4, LWin=8, RCtrl=16, RShift=32, RAlt=64, RWin=128).</p>
          </article>
        {:else}
          <article class="panel">
            <div class="panel-title"><h2>Przypisanie dotyku / przycisków</h2><span>Funkcje przycisków</span></div>
            <div class="row three"><label>Przycisk (slot)<input type="number" min="0" max="15" bind:value={assignSlot} /></label><label>Funkcja<select bind:value={assignAction}>{#each touchActions as action}<option value={action[1]}>{action[0]}</option>{/each}</select></label><button class="primary" onclick={() => applyControl('Przypisanie przycisku', () => Service.SetAssignableAction(selectedIndex, assignSlot, assignAction))}>Przypisz</button></div>
          </article>
        {/if}
      {/if}

      {#if activeTab === 'Spatial'}
        {#if isMouseDevice(activeDevice())}
          <article class="panel"><div class="panel-title"><h2>HRTF / 360 Spatial</h2><span>Nie dotyczy</span></div><p class="muted">Mouse-A nie obsługuje dźwięku przestrzennego.</p></article>
        {:else}
          <article class="panel spatial">
            <img src="/inzone-assets/raw/resources/surround_010_on.png" alt="" />
            <div><h2>HRTF / 360 Spatial</h2><p>Dźwięk przestrzenny 360 / Surround</p><label class="check"><input type="checkbox" bind:checked={surroundEnabled} /> Surround włączony</label><button class="primary" onclick={applySpatial}>Zastosuj Surround</button></div>
          </article>
        {/if}
      {/if}

      {#if activeTab === notificationText.settings}
        <article class="panel">
          <div class="panel-title"><h2>{notificationText.notifications}</h2><span>{notificationText.desktop}</span></div>
          <label class="check"><input type="checkbox" bind:checked={batteryNotificationsEnabled} onchange={() => localStorage.setItem('linzone.battery-notifications', String(batteryNotificationsEnabled))} /> {notificationText.option}</label>
          <p class="muted">{notificationText.description}</p>
        </article>
      {/if}
    </section>
  </div>
</main>
