<script lang="ts">
  import Icon from '../ui/Icon.svelte';
  import { t } from '../i18n/index.svelte.ts';
  import { CODE_LANGUAGES } from '../utils/codeLanguages';

  let {
    codeLanguage = '',
    copied = false,
    canDrag = false,
    canMoveUp = false,
    canMoveDown = false,
    onLanguage = (_language: string) => {},
    onFormat = () => {},
    onCopy = () => {},
    onRemoveFormat = () => {},
    onMoveUp = () => {},
    onMoveDown = () => {},
    onDragStart = (_event: DragEvent) => {},
    onDelete = () => {},
  }: {
    codeLanguage?: string;
    copied?: boolean;
    canDrag?: boolean;
    canMoveUp?: boolean;
    canMoveDown?: boolean;
    onLanguage?: (language: string) => void;
    onFormat?: () => void;
    onCopy?: () => void;
    onRemoveFormat?: () => void;
    onMoveUp?: () => void;
    onMoveDown?: () => void;
    onDragStart?: (event: DragEvent) => void;
    onDelete?: () => void;
  } = $props();

  function preventToolbarBlur(event: MouseEvent) {
    event.preventDefault();
  }
</script>

{#if canDrag}
  <span
    class="icon-btn icon-btn-sm cursor-grab"
    role="button"
    tabindex="0"
    draggable="true"
    aria-label={t('editor.dragCodeBlock')}
    title={t('editor.dragCodeBlock')}
    ondragstart={onDragStart}
  >
    <Icon name="grip" size={20} strokeWidth={4} />
  </span>
  <span class="mx-0.5 h-5 w-px" style="background: var(--border)" aria-hidden="true"></span>
{/if}

<button
  type="button"
  class="icon-btn icon-btn-sm"
  aria-label={t('editor.moveUp')}
  title={t('editor.moveUp')}
  disabled={!canMoveUp}
  onmousedown={preventToolbarBlur}
  onclick={onMoveUp}
>
  <Icon name="chevron-up" size={16} />
</button>
<button
  type="button"
  class="icon-btn icon-btn-sm"
  aria-label={t('editor.moveDown')}
  title={t('editor.moveDown')}
  disabled={!canMoveDown}
  onmousedown={preventToolbarBlur}
  onclick={onMoveDown}
>
  <Icon name="chevron-down" size={16} />
</button>

<span class="mx-0.5 h-5 w-px" style="background: var(--border)" aria-hidden="true"></span>

<select
  aria-label={t('editor.codeLanguage')}
  title={t('editor.codeLanguage')}
  value={codeLanguage}
  onchange={(event) => onLanguage((event.target as HTMLSelectElement).value)}
  class="select select-sm h-7 w-auto max-w-[8.5rem]"
>
  <option value="">{t('editor.plainText')}</option>
  {#if codeLanguage && !CODE_LANGUAGES.some((language) => language.value === codeLanguage)}
    <option value={codeLanguage}>{codeLanguage}</option>
  {/if}
  {#each CODE_LANGUAGES as language (language.value)}
    <option value={language.value}>{language.label}</option>
  {/each}
</select>

<span class="mx-0.5 h-5 w-px" style="background: var(--border)" aria-hidden="true"></span>

<button
  type="button"
  class="icon-btn icon-btn-sm"
  aria-label={t('editor.formatCode')}
  title={t('editor.formatCodeHint')}
  onmousedown={preventToolbarBlur}
  onclick={onFormat}
>
  <Icon name="format" size={16} />
</button>

<button
  type="button"
  class="icon-btn icon-btn-sm {copied ? 'active' : ''}"
  aria-label={copied ? t('editor.codeCopied') : t('editor.copyCode')}
  title={copied ? t('editor.codeCopied') : t('editor.copyCode')}
  onmousedown={preventToolbarBlur}
  onclick={onCopy}
>
  <Icon name={copied ? 'check' : 'copy'} size={16} />
</button>

<span class="mx-0.5 h-5 w-px" style="background: var(--border)" aria-hidden="true"></span>

<button
  type="button"
  class="icon-btn icon-btn-sm"
  aria-label={t('editor.removeCodeFormat')}
  title={t('editor.removeCodeFormat')}
  onmousedown={preventToolbarBlur}
  onclick={onRemoveFormat}
>
  <Icon name="text" size={16} />
</button>

<button
  type="button"
  class="icon-btn icon-btn-sm"
  aria-label={t('editor.deleteCodeBlock')}
  title={t('editor.deleteCodeBlock')}
  onmousedown={preventToolbarBlur}
  onclick={onDelete}
>
  <Icon name="trash" size={16} />
</button>
