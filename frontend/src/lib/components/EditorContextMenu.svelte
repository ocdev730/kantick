<script lang="ts">
  import { tick } from 'svelte';
  import { portal } from '../ui/portal';
  import { t } from '../i18n/index.svelte.ts';

  let {
    x = 0,
    y = 0,
    onCopy = () => {},
    onCut = () => {},
    onClearFormat = () => {},
    onClose = () => {},
  }: {
    x?: number;
    y?: number;
    onCopy?: () => void;
    onCut?: () => void;
    onClearFormat?: () => void;
    onClose?: () => void;
  } = $props();

  let menuEl = $state<HTMLDivElement | null>(null);
  let pos = $state({ left: 0, top: 0 });

  $effect(() => {
    const menu = menuEl;
    const menuX = x;
    const menuY = y;
    if (!menu) return;
    void tick().then(() => {
      if (!menuEl) return;
      const rect = menuEl.getBoundingClientRect();
      const gap = 8;
      const left = Math.max(gap, Math.min(window.innerWidth - rect.width - gap, menuX));
      const top = Math.max(gap, Math.min(window.innerHeight - rect.height - gap, menuY));
      pos = { left, top };
      menuEl.focus({ preventScroll: true });
    });
  });

  $effect(() => {
    const onPointerDown = (event: PointerEvent) => {
      const target = event.target as Node | null;
      if (target && menuEl?.contains(target)) return;
      onClose();
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        event.preventDefault();
        event.stopPropagation();
        event.stopImmediatePropagation();
        onClose();
      }
    };
    const close = () => onClose();
    document.addEventListener('pointerdown', onPointerDown, true);
    document.addEventListener('keydown', onKeyDown, true);
    window.addEventListener('scroll', close, true);
    window.addEventListener('resize', close);
    window.addEventListener('blur', close);
    return () => {
      document.removeEventListener('pointerdown', onPointerDown, true);
      document.removeEventListener('keydown', onKeyDown, true);
      window.removeEventListener('scroll', close, true);
      window.removeEventListener('resize', close);
      window.removeEventListener('blur', close);
    };
  });

  function preventBlur(event: MouseEvent) {
    event.preventDefault();
  }

  function onMenuKeyDown(event: KeyboardEvent) {
    if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return;
    const items = Array.from(menuEl?.querySelectorAll<HTMLButtonElement>('button') ?? []);
    if (!items.length) return;
    event.preventDefault();
    const current = items.indexOf(document.activeElement as HTMLButtonElement);
    const next =
      event.key === 'ArrowDown'
        ? (current + 1) % items.length
        : (current - 1 + items.length) % items.length;
    items[next]?.focus();
  }

  function run(action: () => void) {
    action();
    onClose();
  }
</script>

<div
  bind:this={menuEl}
  use:portal
  class="fixed z-[80] min-w-44 rounded-lg border p-1 shadow-xl outline-none"
  style="left: {pos.left}px; top: {pos.top}px; border-color: var(--border); background: var(--bg-surface); color: var(--text)"
  role="menu"
  tabindex="-1"
  aria-label={t('editor.contextMenu')}
  onkeydown={onMenuKeyDown}
  oncontextmenu={(event) => event.preventDefault()}
>
  <button
    type="button"
    role="menuitem"
    class="menu-item"
    onmousedown={preventBlur}
    onclick={() => run(onCopy)}
  >
    {t('editor.copySelection')}
  </button>
  <button
    type="button"
    role="menuitem"
    class="menu-item"
    onmousedown={preventBlur}
    onclick={() => run(onCut)}
  >
    {t('editor.cutSelection')}
  </button>
  <button
    type="button"
    role="menuitem"
    class="menu-item"
    onmousedown={preventBlur}
    onclick={() => run(onClearFormat)}
  >
    {t('editor.clearFormatting')}
  </button>
</div>
