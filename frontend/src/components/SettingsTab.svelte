<script lang="ts">
  import { translate, type Language } from '../i18n';

  let {
    language,
    closeToTray = $bindable(),
    launchAtLogin = $bindable(),
    batteryNotificationsEnabled = $bindable(),
    bypassDndNotifications = $bindable(),
    batteryPollIntervalSeconds = $bindable(),
    savingAppSettings = false,
    sendingTestNotification = false,
    minPollSeconds = 25,
    maxPollSeconds = 3600,
    onPersistAppSettings,
    onSavePollInterval,
    onSendTestNotification,
  }: {
    language: Language;
    closeToTray: boolean;
    launchAtLogin: boolean;
    batteryNotificationsEnabled: boolean;
    bypassDndNotifications: boolean;
    batteryPollIntervalSeconds: number;
    savingAppSettings?: boolean;
    sendingTestNotification?: boolean;
    minPollSeconds?: number;
    maxPollSeconds?: number;
    onPersistAppSettings: () => void;
    onSavePollInterval: () => void;
    onSendTestNotification: () => void;
  } = $props();

  function t(key: string): string {
    return translate(language, key);
  }
</script>

<section class="panel-card settings-stack">
  <div class="section-header">
    <span class="section-title">{t('Application & System')}</span>
    <span class="section-meta">{t('Desktop')}</span>
  </div>
  <label class="check">
    <input type="checkbox" bind:checked={closeToTray} disabled={savingAppSettings} onchange={onPersistAppSettings} />
    {t('Close to system tray')}
  </label>
  <label class="check">
    <input type="checkbox" bind:checked={launchAtLogin} disabled={savingAppSettings} onchange={onPersistAppSettings} />
    {t('Launch at login')}
  </label>
  <p class="muted">{t('System behavior help')}</p>
</section>

<section class="panel-card settings-stack">
  <div class="section-header">
    <span class="section-title">{t('Notifications')}</span>
    <span class="section-meta">{t('Desktop')}</span>
  </div>
  <div class="settings-row">
    <label class="check">
      <input type="checkbox" bind:checked={batteryNotificationsEnabled} disabled={savingAppSettings} onchange={onPersistAppSettings} />
      {t('Low-battery notifications')}
    </label>
    <button onclick={onSendTestNotification} disabled={sendingTestNotification}>
      {t(sendingTestNotification ? 'Sending test notification' : 'Send test notification')}
    </button>
  </div>
  <label class="check">
    <input type="checkbox" bind:checked={bypassDndNotifications} disabled={savingAppSettings} onchange={onPersistAppSettings} />
    {t('Bypass Do Not Disturb mode')}
  </label>
  <p class="muted">{t('Bypass Do Not Disturb help')}</p>
  <p class="muted">{t('Notify when a headset or either earbud reaches 50%, 25%, or 10% battery. Uses Freedesktop Notifications (KDE Plasma and other compatible Linux desktops); the charging case is excluded.')}</p>
  <label>
    {t('Battery polling interval (seconds)')}
    <input type="number" min={minPollSeconds} max={maxPollSeconds} step="1" bind:value={batteryPollIntervalSeconds} onchange={onSavePollInterval} />
  </label>
  <p class="muted">{t('Battery polling interval help')}</p>
</section>
