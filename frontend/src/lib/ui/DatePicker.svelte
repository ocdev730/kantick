<script lang="ts">
  import { tick } from 'svelte';
  import Icon from './Icon.svelte';
  import { dismissable } from './dismissable';
  import { portal } from './portal';
  import { anchored } from './anchored';
  import { formatDate, todayISO } from '../utils/dates';
  import { getLocaleTag, t } from '../i18n/index.svelte.ts';

  let {
    value = $bindable(''),
    id = '',
    ariaLabel = '',
    disabled = false,
    min = '',
    max = '',
    invalid = false,
    align = 'left',
    onChange,
  }: {
    value?: string;
    id?: string;
    ariaLabel?: string;
    disabled?: boolean;
    min?: string;
    max?: string;
    invalid?: boolean;
    align?: 'left' | 'right';
    onChange?: (value: string) => void;
  } = $props();

  let open = $state(false);
  let viewYear = $state(0);
  let viewMonth = $state(0);
  let focusedDay = $state('');
  let triggerEl = $state<HTMLButtonElement | null>(null);
  let popoverEl = $state<HTMLDivElement | null>(null);

  const WEEKDAY_DATES = [0, 1, 2, 3, 4, 5, 6].map((offset) => new Date(2024, 0, 1 + offset));

  const weekdays = $derived(
    WEEKDAY_DATES.map((date) =>
      new Intl.DateTimeFormat(getLocaleTag(), { weekday: 'short' })
        .format(date)
        .replace('.', '')
        .slice(0, 3),
    ),
  );

  const display = $derived(value ? formatDate(value) : '');
  const today = $derived(todayISO());

  const monthLabel = $derived.by(() => {
    const label = new Intl.DateTimeFormat(getLocaleTag(), {
      month: 'long',
      year: 'numeric',
    }).format(new Date(viewYear, viewMonth, 1));
    return label.charAt(0).toUpperCase() + label.slice(1);
  });

  interface CalendarCell {
    iso: string;
    day: number;
    disabled: boolean;
    selected: boolean;
    today: boolean;
  }

  const cells = $derived.by(() => {
    const result: Array<CalendarCell | null> = [];
    const first = new Date(viewYear, viewMonth, 1);
    const offset = (first.getDay() + 6) % 7;
    const daysInMonth = new Date(viewYear, viewMonth + 1, 0).getDate();
    for (let i = 0; i < offset; i++) result.push(null);
    for (let day = 1; day <= daysInMonth; day++) {
      const iso = isoDate(viewYear, viewMonth, day);
      result.push({
        iso,
        day,
        disabled: isOutOfRange(iso),
        selected: iso === value,
        today: iso === today,
      });
    }
    while (result.length % 7 !== 0) result.push(null);
    return result;
  });

  function isoDate(year: number, monthIndex: number, day: number): string {
    return `${year}-${String(monthIndex + 1).padStart(2, '0')}-${String(day).padStart(2, '0')}`;
  }

  function parseISO(iso: string): Date {
    const [year, month, day] = iso.slice(0, 10).split('-').map(Number);
    return new Date(year, (month || 1) - 1, day || 1);
  }

  function isOutOfRange(iso: string): boolean {
    return Boolean((min && iso < min) || (max && iso > max));
  }

  function openCalendar(): void {
    if (disabled) return;
    const base = parseISO(value || todayISO());
    viewYear = base.getFullYear();
    viewMonth = base.getMonth();
    focusedDay = value && !isOutOfRange(value) ? value : todayISO();
    open = true;
    void tick().then(focusFocusedDay);
  }

  function toggleCalendar(): void {
    if (open) {
      open = false;
      return;
    }
    openCalendar();
  }

  function closeCalendar(): void {
    open = false;
  }

  function focusFocusedDay(): void {
    if (!popoverEl) return;
    const selector = `[data-day="${focusedDay}"]:not(:disabled)`;
    const button =
      popoverEl.querySelector<HTMLButtonElement>(selector) ??
      popoverEl.querySelector<HTMLButtonElement>('[data-day]:not(:disabled)');
    button?.focus();
  }

  function selectDate(iso: string): void {
    if (isOutOfRange(iso)) return;
    value = iso;
    onChange?.(iso);
    open = false;
    void tick().then(() => triggerEl?.focus());
  }

  function clearDate(): void {
    value = '';
    onChange?.('');
    open = false;
    void tick().then(() => triggerEl?.focus());
  }

  function moveFocus(days: number): void {
    const current = parseISO(focusedDay || todayISO());
    current.setDate(current.getDate() + days);
    const iso = isoDate(current.getFullYear(), current.getMonth(), current.getDate());
    if (isOutOfRange(iso)) return;
    viewYear = current.getFullYear();
    viewMonth = current.getMonth();
    focusedDay = iso;
    void tick().then(focusFocusedDay);
  }

  function moveMonth(delta: number): void {
    const current = parseISO(focusedDay || todayISO());
    const target = new Date(viewYear, viewMonth + delta, 1);
    const maxDay = new Date(target.getFullYear(), target.getMonth() + 1, 0).getDate();
    const day = Math.min(current.getDate(), maxDay);
    target.setDate(day);
    viewYear = target.getFullYear();
    viewMonth = target.getMonth();
    focusedDay = isoDate(target.getFullYear(), target.getMonth(), day);
    void tick().then(focusFocusedDay);
  }

  function handlePopoverKeydown(e: KeyboardEvent): void {
    if (!open) return;
    if (e.key === 'Escape') {
      e.preventDefault();
      e.stopPropagation();
      open = false;
      triggerEl?.focus();
      return;
    }
    if (e.key === 'ArrowLeft') {
      e.preventDefault();
      moveFocus(-1);
    } else if (e.key === 'ArrowRight') {
      e.preventDefault();
      moveFocus(1);
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      moveFocus(-7);
    } else if (e.key === 'ArrowDown') {
      e.preventDefault();
      moveFocus(7);
    } else if (e.key === 'PageUp') {
      e.preventDefault();
      moveMonth(-1);
    } else if (e.key === 'PageDown') {
      e.preventDefault();
      moveMonth(1);
    }
  }

  function handleTriggerKeydown(e: KeyboardEvent): void {
    if (e.key === 'Escape' && open) {
      e.preventDefault();
      e.stopPropagation();
      open = false;
    }
  }

  const todayDisabled = $derived(isOutOfRange(todayISO()));
</script>

<div
  data-datepicker-root
  use:dismissable={{
    enabled: open,
    onDismiss: closeCalendar,
    extra: () => popoverEl,
  }}
>
  <button
    bind:this={triggerEl}
    {id}
    type="button"
    class="input flex w-full items-center justify-between gap-2 text-left"
    style={invalid ? 'border-color: var(--danger)' : ''}
    {disabled}
    aria-label={ariaLabel || undefined}
    aria-haspopup="dialog"
    aria-expanded={open}
    data-invalid={invalid ? 'true' : undefined}
    onclick={toggleCalendar}
    onkeydown={handleTriggerKeydown}
  >
    <span class={value ? '' : 'opacity-60'}>{display || t('datePicker.placeholder')}</span>
    <Icon name="calendar" size={15} />
  </button>

  {#if open}
    <div
      bind:this={popoverEl}
      data-datepicker-popover
      class="menu-surface fixed z-[60] w-72 max-w-[calc(100vw-1rem)] p-3"
      role="dialog"
      tabindex="-1"
      aria-label={ariaLabel || t('datePicker.label')}
      use:portal
      use:anchored={{ anchor: triggerEl, align, offset: 6 }}
      onkeydown={handlePopoverKeydown}
    >
      <div class="mb-2 flex items-center justify-between gap-2">
        <button
          type="button"
          class="icon-btn icon-btn-sm"
          aria-label={t('datePicker.prevMonth')}
          title={t('datePicker.prevMonth')}
          onclick={() => moveMonth(-1)}
        >
          <Icon name="chevron-left" size={15} />
        </button>
        <span class="text-sm font-semibold" style="color: var(--text)" aria-live="polite">
          {monthLabel}
        </span>
        <button
          type="button"
          class="icon-btn icon-btn-sm"
          aria-label={t('datePicker.nextMonth')}
          title={t('datePicker.nextMonth')}
          onclick={() => moveMonth(1)}
        >
          <Icon name="chevron-right" size={15} />
        </button>
      </div>

      <div class="mb-1 grid grid-cols-7 gap-1 text-center text-[11px] font-medium">
        {#each weekdays as weekday, i (i)}
          <span style="color: var(--text-muted)">{weekday}</span>
        {/each}
      </div>

      <div class="grid grid-cols-7 gap-1">
        {#each cells as cell, i (i)}
          {#if cell}
            <button
              type="button"
              data-day={cell.iso}
              class="calendar-day h-9 w-full rounded-md text-xs tabular-nums"
              style={cell.selected
                ? 'background: var(--accent); color: var(--accent-contrast); font-weight: 600'
                : cell.today
                  ? 'box-shadow: inset 0 0 0 1px var(--accent); color: var(--accent); font-weight: 600'
                  : ''}
              disabled={cell.disabled}
              aria-label={formatDate(cell.iso)}
              aria-pressed={cell.selected}
              aria-current={cell.today ? 'date' : undefined}
              onclick={() => selectDate(cell.iso)}
              onfocus={() => (focusedDay = cell.iso)}
            >
              {cell.day}
            </button>
          {:else}
            <span aria-hidden="true"></span>
          {/if}
        {/each}
      </div>

      <div
        class="mt-3 flex items-center justify-between gap-2 border-t pt-2"
        style="border-color: var(--border)"
      >
        <button
          type="button"
          class="btn btn-secondary btn-sm"
          disabled={todayDisabled}
          onclick={() => selectDate(todayISO())}
        >
          {t('datePicker.today')}
        </button>
        <button type="button" class="btn btn-ghost btn-sm" disabled={!value} onclick={clearDate}>
          {t('datePicker.clear')}
        </button>
      </div>
    </div>
  {/if}
</div>

<style>
  .calendar-day:hover:not(:disabled) {
    background: var(--bg-hover);
  }
  .calendar-day:disabled {
    opacity: 0.35;
  }
</style>
