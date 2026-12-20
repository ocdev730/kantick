<script lang="ts">
  import { tick } from 'svelte';
  import Modal from '../ui/Modal.svelte';
  import Button from '../ui/Button.svelte';
  import IconButton from '../ui/IconButton.svelte';
  import Icon from '../ui/Icon.svelte';
  import { t } from '../i18n/index.svelte.ts';
  import { formatCodeText } from 'text-rich-editor-ts/codeFormat';
  import { CODE_LANGUAGES } from '../utils/codeLanguages';

  interface PreviewToken {
    from: number;
    to: number;
    class: string;
  }

  interface PreviewSegment {
    text: string;
    class: string;
  }

  let {
    open = false,
    initialText = '',
    onClose = () => {},
    onInsert = (_language: string, _format: boolean, _text: string) => {},
  }: {
    open?: boolean;
    initialText?: string;
    onClose?: () => void;
    onInsert?: (language: string, format: boolean, text: string) => void;
  } = $props();

  let language = $state('');
  let format = $state(false);
  let code = $state('');
  let languageSelect = $state<HTMLSelectElement | undefined>();
  let tokens = $state.raw<PreviewToken[]>([]);

  const previewText = $derived(format ? formatCodeText(code, language) : code);
  const previewSegments = $derived.by((): PreviewSegment[] => {
    if (!previewText) return [];
    if (!tokens.length) return [{ text: previewText, class: '' }];
    const segments: PreviewSegment[] = [];
    let pos = 0;
    for (const token of tokens) {
      if (token.from > pos) {
        segments.push({ text: previewText.slice(pos, token.from), class: '' });
      }
      segments.push({ text: previewText.slice(token.from, token.to), class: token.class });
      pos = token.to;
    }
    if (pos < previewText.length) {
      segments.push({ text: previewText.slice(pos), class: '' });
    }
    return segments;
  });

  $effect(() => {
    if (!open) return;
    language = '';
    format = false;
    code = initialText;
    tokens = [];
    tick().then(() => {
      if (open) languageSelect?.focus();
    });
  });

  $effect(() => {
    const source = previewText;
    const lang = language;
    let cancelled = false;
    tokens = [];
    if (!source || !lang) return;
    void (async () => {
      try {
        const lib = await import('text-rich-editor-ts/plugins/codeHighlight');
        const grammar = lib.resolveLanguage(lang);
        if (!grammar) return;
        const ranges = await lib.tokenizeRanges(source, grammar);
        if (!cancelled) tokens = ranges;
      } catch {
        // Preview stays as plain text if the language grammar cannot load.
      }
    })();
    return () => {
      cancelled = true;
    };
  });

  function insert() {
    onInsert(language, format, code);
  }
</script>

<Modal {open} {onClose} size="lg" ariaLabelledBy="code-block-dialog-title">
  <div class="flex items-center justify-between border-b p-4" style="border-color: var(--border)">
    <div class="flex items-center gap-2">
      <Icon name="code" size={18} />
      <h2 id="code-block-dialog-title" class="text-base font-semibold" style="color: var(--text)">
        {t('editor.codeBlockTitle')}
      </h2>
    </div>
    <IconButton icon="x" label={t('common.close')} onclick={onClose} />
  </div>

  <div class="grid gap-4 overflow-y-auto p-4 md:grid-cols-2">
    <div class="grid min-w-0 gap-4 content-start">
      <div>
        <label for="code-block-language" class="mb-1 block text-sm font-medium">
          {t('editor.codeLanguage')}
        </label>
        <select
          id="code-block-language"
          bind:this={languageSelect}
          bind:value={language}
          class="select w-full"
        >
          <option value="">{t('editor.plainText')}</option>
          {#each CODE_LANGUAGES as option (option.value)}
            <option value={option.value}>{option.label}</option>
          {/each}
        </select>
      </div>

      <label class="flex cursor-pointer items-center gap-2 text-sm">
        <input type="checkbox" bind:checked={format} />
        <span>{t('editor.codeFormatOnInsert')}</span>
      </label>

      <div>
        <label for="code-block-code" class="mb-1 block text-sm font-medium">
          {t('editor.codeBlockText')}
        </label>
        <textarea
          id="code-block-code"
          bind:value={code}
          placeholder={t('editor.codeBlockTextPlaceholder')}
          spellcheck="false"
          autocomplete="off"
          class="input min-h-[220px] w-full resize-y font-mono text-sm"></textarea>
      </div>
    </div>

    <div class="min-w-0">
      <span class="mb-1 block text-sm font-medium">{t('editor.codeBlockPreview')}</span>
      <pre
        class="code-preview min-h-[220px] max-h-[340px] overflow-auto rounded-md border p-3 font-mono text-sm"
        aria-label={t('editor.codeBlockPreview')}><code
          >{#each previewSegments as segment, index (index)}<span class={segment.class}
              >{segment.text}</span
            >{/each}</code
        ></pre>
    </div>
  </div>

  <div
    class="flex flex-wrap justify-end gap-2 border-t p-4"
    style="border-color: var(--border); background: var(--bg-subtle)"
  >
    <Button variant="secondary" onclick={onClose}>{t('common.cancel')}</Button>
    <Button variant="primary" icon="code" onclick={insert}>{t('editor.codeBlockInsert')}</Button>
  </div>
</Modal>

<style>
  .code-preview {
    margin: 0;
    border-color: #2a3140;
    background: #111827;
    color: #f9fafb;
    white-space: pre;
    tab-size: 2;
  }
  .code-preview :global(.shj-syn-cmnt) {
    color: #76839a;
    font-style: italic;
  }
  .code-preview :global(.shj-syn-err),
  .code-preview :global(.shj-syn-kwd) {
    color: #c678dd;
  }
  .code-preview :global(.shj-syn-num),
  .code-preview :global(.shj-syn-bool) {
    color: #d19a66;
  }
  .code-preview :global(.shj-syn-str),
  .code-preview :global(.shj-syn-func) {
    color: #61afef;
  }
  .code-preview :global(.shj-syn-type) {
    color: #56b6c2;
  }
  .code-preview :global(.shj-syn-class) {
    color: #e5c07b;
  }
  .code-preview :global(.shj-syn-oper),
  .code-preview :global(.shj-syn-section) {
    color: #c678dd;
  }
  .code-preview :global(.shj-syn-var),
  .code-preview :global(.shj-syn-deleted) {
    color: #e06c75;
  }
  .code-preview :global(.shj-syn-insert) {
    color: #98c379;
  }
</style>
