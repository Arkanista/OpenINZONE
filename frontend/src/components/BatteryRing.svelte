<script lang="ts">
  import { translate, type Language } from '../i18n';

  export type BatteryCell = { percent: number; status: number };

  let {
    title,
    kind,
    cell = null,
    language,
    emptyLabel,
  }: {
    title: string;
    kind: 'left' | 'right' | 'case' | 'headset';
    cell?: BatteryCell | null;
    language: Language;
    emptyLabel?: string;
  } = $props();

  const ringCircumference = 2 * Math.PI * 40;

  function t(key: string): string {
    return translate(language, key);
  }

  function batteryColor(c?: BatteryCell | null): string {
    if (!c) return '#464654';
    if (c.percent > 50) return '#22C55E';
    if (c.percent >= 20) return '#F59E0B';
    return '#EF4444';
  }

  function ringDashOffset(c?: BatteryCell | null): number {
    if (!c || c.percent <= 0) return ringCircumference;
    return ringCircumference * (1 - Math.min(100, c.percent) / 100);
  }

  function cardStatus(c?: BatteryCell | null, fallback?: string): { text: string; kind: 'charging' | 'low' | 'dim' | 'ok' } {
    if (!c) return { text: fallback ?? t('No data'), kind: 'dim' };
    if (c.status === 1) return { text: t('Charging'), kind: 'charging' };
    if (c.percent < 20) return { text: t('Low battery'), kind: 'low' };
    return { text: t('Connected'), kind: 'ok' };
  }

  const st = $derived(cardStatus(cell, emptyLabel));
</script>

<div class="battery-card">
  <span class="battery-card-title">{title}</span>
  <svg class="battery-ring" viewBox="0 0 96 96" aria-hidden="true">
    <circle cx="48" cy="48" r="40" fill="none" stroke="#2A2A35" stroke-width="7" />
    {#if cell && cell.percent > 0}
      <circle
        cx="48"
        cy="48"
        r="40"
        fill="none"
        stroke={batteryColor(cell)}
        stroke-width="7"
        stroke-linecap="round"
        stroke-dasharray={ringCircumference}
        stroke-dashoffset={ringDashOffset(cell)}
        transform="rotate(-90 48 48)"
      />
    {/if}
    {#if kind === 'case'}
      <!-- Sony INZONE Buds rounded pebble charging case -->
      <rect
        x="34.5"
        y="21"
        width="27"
        height="20.5"
        rx="7.5"
        fill={cell ? 'rgba(216,216,230,0.08)' : 'rgba(106,106,120,0.06)'}
        stroke={cell ? '#D8D8E6' : '#6A6A78'}
        stroke-width="1.8"
      />
      <line x1="35" y1="29" x2="61" y2="29" stroke={cell ? '#D8D8E6' : '#6A6A78'} stroke-width="1.4" />
      <rect x="44.2" y="27.8" width="7.6" height="2.4" rx="1.2" fill={cell ? '#7B5CFF' : '#555564'} />
      <circle cx="48" cy="35" r="1.4" fill={cell ? '#7B5CFF' : '#555564'} />
    {:else if kind === 'left' || kind === 'right'}
      <!-- Sony INZONE Buds sculpted ergonomic shell + silicone ear tip -->
      <g transform={kind === 'right' ? 'translate(96 0) scale(-1 1)' : undefined}>
        <path
          d="M44.5 21 C39.7 21 37.5 24.4 37.5 29.2 C37.5 34.8 40.3 41.8 44.7 41.8 C47.3 41.8 48.7 39.5 48.9 36.2 V31.1 H51.8 V32.8 C55.9 32.8 58.5 31.0 58.5 28.7 C58.5 26.4 55.9 24.6 51.8 24.6 V26.3 H48.9 V24.8 C48.7 22.3 47.1 21 44.5 21 Z"
          fill={cell ? 'rgba(216,216,230,0.08)' : 'rgba(106,106,120,0.06)'}
          stroke={cell ? '#D8D8E6' : '#6A6A78'}
          stroke-width="1.8"
          stroke-linejoin="round"
          stroke-linecap="round"
        />
        <line x1="51.8" y1="25.6" x2="51.8" y2="31.8" stroke={cell ? '#7B5CFF' : '#555564'} stroke-width="1.6" stroke-linecap="round" />
        <line x1="42.5" y1="25.8" x2="42.5" y2="31.4" stroke={cell ? '#7B5CFF' : '#555564'} stroke-width="2" stroke-linecap="round" />
      </g>
    {:else}
      <!-- Over-ear INZONE headset arc -->
      <path d="M35.5 32.5 v-1.5 a12.5 12.5 0 0 1 25 0 v1.5" fill="none" stroke={cell ? '#D8D8E6' : '#6A6A78'} stroke-width="1.9" stroke-linecap="round" />
      <rect x="33" y="32" width="5" height="9.5" rx="2.5" fill={cell ? 'rgba(123,92,255,0.22)' : 'rgba(85,85,100,0.12)'} stroke={cell ? '#7B5CFF' : '#555564'} stroke-width="1.8" />
      <rect x="58" y="32" width="5" height="9.5" rx="2.5" fill={cell ? 'rgba(123,92,255,0.22)' : 'rgba(85,85,100,0.12)'} stroke={cell ? '#7B5CFF' : '#555564'} stroke-width="1.8" />
    {/if}
    <text
      x="48"
      y="66"
      text-anchor="middle"
      fill={cell ? '#F5F5F7' : '#6A6A78'}
      font-size="16"
      font-weight="800"
    >
      {cell ? `${cell.percent}%${cell.status === 1 ? '⚡' : ''}` : '--%'}
    </text>
  </svg>
  <span class="battery-status {st.kind}">{st.text}</span>
</div>
