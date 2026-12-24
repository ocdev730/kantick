<script lang="ts">
  import { EMOJI_GROUPS } from './emojis';
  import { getCatalogGroups, normalizeSearch, stripVariation } from './emojiCatalog';
  import Icon from './Icon.svelte';
  import { getLocale, t } from '../i18n/index.svelte.ts';

  let {
    value = '',
    onSelect = () => {},
  }: {
    value?: string;
    onSelect?: (emoji: string) => void;
  } = $props();

  const SEARCH_DEBOUNCE_MS = 250;

  let query = $state('');
  let debouncedQuery = $state('');
  let activeGroup = $state('featured');

  $effect(() => {
    const term = query;
    const timer = setTimeout(() => {
      debouncedQuery = term;
    }, SEARCH_DEBOUNCE_MS);
    return () => clearTimeout(timer);
  });

  function clearQuery() {
    query = '';
    debouncedQuery = '';
  }

  const catalog = $derived(getCatalogGroups(getLocale()));

  interface PickerSection {
    id: string;
    title: string | null;
    emojis: { emoji: string; label: string }[];
  }

  const sections = $derived.by<PickerSection[]>(() => {
    const rawQuery = debouncedQuery.trim();
    const needle = normalizeSearch(rawQuery);

    if (needle) {
      const cleanQuery = stripVariation(rawQuery);
      return catalog
        .map((group) => ({
          id: group.id,
          title: t(group.labelKey),
          emojis: group.emojis
            .filter(
              (item) => item.search.includes(needle) || stripVariation(item.emoji) === cleanQuery,
            )
            .map((item) => ({ emoji: item.emoji, label: item.label })),
        }))
        .filter((section) => section.emojis.length > 0);
    }

    if (activeGroup === 'featured') {
      return EMOJI_GROUPS.map((group) => ({
        id: group.id,
        title: t(group.labelKey),
        emojis: group.emojis.map((item) => ({ emoji: item.emoji, label: '' })),
      }));
    }

    const group = catalog.find((item) => item.id === activeGroup);
    if (!group) return [];
    return [
      {
        id: group.id,
        title: null,
        emojis: group.emojis.map((item) => ({ emoji: item.emoji, label: item.label })),
      },
    ];
  });

  // Skin-tone variants of the selected emoji (or of the selected base emoji).
  const skinOptions = $derived.by(() => {
    if (!value) return [];
    const current = stripVariation(value);
    for (const group of catalog) {
      for (const item of group.emojis) {
        if (stripVariation(item.emoji) === current) {
          return item.skins.length > 0 ? [item.emoji, ...item.skins] : [];
        }
        if (item.skins.some((skin) => stripVariation(skin) === current)) {
          return [item.emoji, ...item.skins];
        }
      }
    }
    return [];
  });

  function isSelected(emoji: string): boolean {
    return stripVariation(value) === stripVariation(emoji);
  }
</script>

<div>
  <div class="relative mb-2">
    <span
      class="pointer-events-none absolute top-1/2 left-2.5 -translate-y-1/2"
      style="color: var(--text-muted)"
    >
      <Icon name="search" size={14} />
    </span>
    <input
      type="text"
      class="input input-sm pr-8 pl-8"
      placeholder={t('config.iconSearch')}
      aria-label={t('config.iconSearch')}
      bind:value={query}
    />
  </div>

  <div class="mb-2 flex flex-wrap gap-1">
    <button
      type="button"
      class="icon-tab {activeGroup === 'featured' && !debouncedQuery.trim() ? 'active' : ''}"
      aria-pressed={activeGroup === 'featured' && !debouncedQuery.trim()}
      onclick={() => {
        activeGroup = 'featured';
        clearQuery();
      }}
    >
      {t('config.iconFeatured')}
    </button>
    {#each catalog as group (group.id)}
      <button
        type="button"
        class="icon-tab {activeGroup === group.id && !debouncedQuery.trim() ? 'active' : ''}"
        aria-pressed={activeGroup === group.id && !debouncedQuery.trim()}
        onclick={() => {
          activeGroup = group.id;
          clearQuery();
        }}
      >
        {t(group.labelKey)}
      </button>
    {/each}
  </div>

  <div class="scroll-area icon-board" role="group" aria-label={t('config.iconBoard')}>
    {#if sections.length === 0}
      <p class="px-1 py-4 text-center text-xs" style="color: var(--text-muted)">
        {t('config.iconNoResults')}
      </p>
    {:else}
      {#each sections as section (section.id)}
        <div class="mb-2 last:mb-0">
          {#if section.title}
            <p
              class="mb-1 px-0.5 text-[10px] font-semibold tracking-wide uppercase"
              style="color: var(--text-muted)"
            >
              {section.title}
            </p>
          {/if}
          <div class="icon-grid">
            {#each section.emojis as item (item.emoji)}
              <button
                type="button"
                class="icon-cell {isSelected(item.emoji) ? 'selected' : ''}"
                aria-label={t('config.pickIcon', { icon: item.emoji })}
                aria-pressed={isSelected(item.emoji)}
                title={item.label || item.emoji}
                onclick={() => onSelect(item.emoji)}
              >
                {item.emoji}
              </button>
            {/each}
          </div>
        </div>
      {/each}
    {/if}
  </div>

  {#if skinOptions.length > 0}
    <div class="mt-2 flex flex-wrap items-center gap-1.5">
      <span class="text-xs" style="color: var(--text-muted)">{t('config.iconSkinTone')}</span>
      {#each skinOptions as option (option)}
        <button
          type="button"
          class="icon-cell skin-cell {isSelected(option) ? 'selected' : ''}"
          aria-label={t('config.pickIcon', { icon: option })}
          aria-pressed={isSelected(option)}
          title={option}
          onclick={() => onSelect(option)}
        >
          {option}
        </button>
      {/each}
    </div>
  {/if}
</div>

<style>
  .icon-tab {
    border: 1px solid var(--border);
    border-radius: 999px;
    padding: 0.12rem 0.55rem;
    font-size: 0.72rem;
    font-weight: 500;
    line-height: 1.1rem;
    color: var(--text-muted);
    background: transparent;
    cursor: pointer;
    transition:
      background-color 0.12s ease,
      color 0.12s ease,
      border-color 0.12s ease;
  }

  .icon-tab:hover {
    background: var(--bg-hover);
    color: var(--text);
  }

  .icon-tab.active {
    background: var(--accent-soft);
    border-color: var(--accent-border);
    color: var(--accent);
  }

  .icon-board {
    max-height: 15rem;
    padding: 0.375rem;
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
    background: var(--bg-subtle);
  }

  .icon-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(2.25rem, 1fr));
    gap: 0.375rem;
  }

  .icon-cell {
    display: flex;
    align-items: center;
    justify-content: center;
    height: 2.25rem;
    width: 100%;
    border: 1px solid transparent;
    border-radius: var(--radius-sm);
    background: transparent;
    font-size: 1.2rem;
    line-height: 1;
    cursor: pointer;
    transition:
      background-color 0.12s ease,
      border-color 0.12s ease,
      box-shadow 0.12s ease;
  }

  .skin-cell {
    width: 2.25rem;
    flex-shrink: 0;
  }

  .icon-cell:hover {
    background: var(--bg-hover);
  }

  .icon-cell.selected {
    background: var(--accent-soft);
    border-color: var(--accent);
    box-shadow: 0 0 0 2px var(--accent-border);
  }
</style>
