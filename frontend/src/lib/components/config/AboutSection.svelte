<script lang="ts">
  import { onMount } from 'svelte';
  import * as App from '../../../../bindings/task-todo/app';
  import { THIRD_PARTY_LIBRARIES } from '../../thirdParty';
  import { t } from '../../i18n/index.svelte.ts';

  let appVersion = $state('');
  let licenses = $state({ app: '', third_party: '' });

  type NoticeBlock = {
    kind: 'heading' | 'subheading' | 'item' | 'paragraph';
    text: string;
    indent: number;
  };

  function cleanInline(text: string): string {
    return text
      .replace(/\[([^\]]+)\]\(([^)]+)\)/g, '$1 ($2)')
      .replace(/\*\*([^*]+)\*\*/g, '$1')
      .replace(/`([^`]+)`/g, '$1');
  }

  function parseNotice(markdown: string): NoticeBlock[] {
    const blocks: NoticeBlock[] = [];
    let paragraph: string[] = [];
    const flush = () => {
      if (paragraph.length) {
        blocks.push({ kind: 'paragraph', text: cleanInline(paragraph.join(' ')), indent: 0 });
        paragraph = [];
      }
    };

    for (const raw of markdown.split(/\r?\n/)) {
      const line = raw.trimEnd();
      if (!line.trim()) {
        flush();
        continue;
      }
      if (line.startsWith('# ')) {
        flush();
        continue;
      }
      if (line.startsWith('### ')) {
        flush();
        blocks.push({ kind: 'subheading', text: cleanInline(line.slice(4)), indent: 0 });
        continue;
      }
      if (line.startsWith('## ')) {
        flush();
        blocks.push({ kind: 'heading', text: cleanInline(line.slice(3)), indent: 0 });
        continue;
      }
      const bullet = line.match(/^(\s*)- (.*)$/);
      if (bullet) {
        flush();
        blocks.push({ kind: 'item', text: cleanInline(bullet[2]), indent: bullet[1].length });
        continue;
      }
      paragraph.push(line.trim());
    }
    flush();
    return blocks;
  }

  const thirdPartyBlocks = $derived(parseNotice(licenses.third_party));
  const frontendLibraries = $derived(
    THIRD_PARTY_LIBRARIES.filter((library) => library.group === 'frontend'),
  );
  const goLibraries = $derived(THIRD_PARTY_LIBRARIES.filter((library) => library.group === 'go'));

  onMount(() => {
    void loadAppVersion();
    void loadLicenses();
  });

  async function loadAppVersion() {
    try {
      appVersion = await App.GetAppVersion();
    } catch (e) {
      console.error('Error loading app version:', e);
    }
  }

  async function loadLicenses() {
    try {
      const result = await App.GetLicenses();
      licenses = {
        app: result?.app ?? '',
        third_party: result?.third_party ?? '',
      };
    } catch (e) {
      console.error('Error loading licenses:', e);
    }
  }
</script>

<div class="card max-w-2xl space-y-5 p-5">
  <div>
    <h2 class="text-base font-semibold" style="color: var(--text)">
      {t('config.aboutTitle')}
    </h2>
    <p class="mt-1 text-sm" style="color: var(--text-muted)">
      {t('config.aboutDescription')}
    </p>
  </div>

  {#if appVersion}
    <div>
      <span class="mb-1 block text-sm font-medium" style="color: var(--text-secondary)">
        {t('config.version')}
      </span>
      <code
        class="inline-block rounded-md border px-2 py-1 text-xs tabular-nums"
        style="border-color: var(--border); background: var(--bg-subtle); color: var(--text-muted)"
      >
        v{appVersion}
      </code>
    </div>
  {/if}

  {#if licenses.app}
    <div>
      <h3 class="mb-1 text-sm font-medium" style="color: var(--text-secondary)">
        {t('config.aboutLicense')}
      </h3>
      <pre
        class="max-h-64 overflow-auto rounded-md border p-3 text-xs whitespace-pre-wrap"
        style="border-color: var(--border); background: var(--bg-subtle); color: var(--text-muted)">{licenses.app}</pre>
    </div>
  {/if}

  {#if licenses.third_party}
    <div>
      <h3 class="text-sm font-medium" style="color: var(--text-secondary)">
        {t('config.aboutThirdParty')}
      </h3>
      <p class="mt-1 text-xs" style="color: var(--text-muted)">
        {t('config.aboutThirdPartyHint')}
      </p>
      <div
        class="mt-2 max-h-96 overflow-auto rounded-md border p-3"
        style="border-color: var(--border); background: var(--bg-subtle)"
      >
        <h4 class="text-xs font-semibold tracking-wide uppercase" style="color: var(--text-muted)">
          {t('config.aboutThirdPartyFrontend')}
        </h4>
        <div class="mt-2 space-y-1">
          {#each frontendLibraries as library (library.name)}
            <div class="flex items-center justify-between gap-3 text-xs">
              <span class="truncate" style="color: var(--text-secondary)" title={library.name}>
                {library.name}
              </span>
              <code
                class="flex-shrink-0 rounded px-1.5 py-0.5 tabular-nums"
                style="background: var(--bg-hover); color: var(--text-muted)"
              >
                {library.version}
              </code>
            </div>
          {/each}
        </div>
        <h4
          class="mt-4 text-xs font-semibold tracking-wide uppercase"
          style="color: var(--text-muted)"
        >
          {t('config.aboutThirdPartyGo')}
        </h4>
        <div class="mt-2 space-y-1">
          {#each goLibraries as library (library.name)}
            <div class="flex items-center justify-between gap-3 text-xs">
              <span class="truncate" style="color: var(--text-secondary)" title={library.name}>
                {library.name}
              </span>
              <code
                class="flex-shrink-0 rounded px-1.5 py-0.5 tabular-nums"
                style="background: var(--bg-hover); color: var(--text-muted)"
              >
                {library.version}
              </code>
            </div>
          {/each}
        </div>
      </div>
      <details class="mt-2">
        <summary class="cursor-pointer text-xs font-medium" style="color: var(--text-secondary)">
          {t('config.aboutThirdPartyFull')}
        </summary>
        <div
          class="mt-2 max-h-64 overflow-auto rounded-md border p-3"
          style="border-color: var(--border); background: var(--bg-subtle)"
        >
          {#each thirdPartyBlocks as block, index (index)}
            {#if block.kind === 'heading'}
              <h4 class="mt-4 text-sm font-semibold first:mt-0" style="color: var(--text)">
                {block.text}
              </h4>
            {:else if block.kind === 'subheading'}
              <h5 class="mt-3 text-xs font-semibold" style="color: var(--text-secondary)">
                {block.text}
              </h5>
            {:else if block.kind === 'item'}
              <p
                class="mt-1 text-xs leading-relaxed"
                style="margin-left: {block.indent ? '1rem' : '0'}; color: var(--text-secondary)"
              >
                {block.text}
              </p>
            {:else}
              <p class="mt-2 text-xs leading-relaxed" style="color: var(--text-muted)">
                {block.text}
              </p>
            {/if}
          {/each}
        </div>
      </details>
    </div>
  {/if}
</div>
