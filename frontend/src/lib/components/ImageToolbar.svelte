<script lang="ts">
  import Icon from '../ui/Icon.svelte';
  import type { IconName } from '../ui/icons';
  import { t } from '../i18n/index.svelte.ts';
  import type { MessageKey } from '../i18n/messages.ts';
  import type { ImageAlign, ImageWidth, SelectedImage } from 'text-rich-editor-ts/controller';

  let {
    selectedImage,
    canMoveDown,
    onWidth,
    onAlign,
    onMove,
    onEditAlt,
    onReplace,
    onDragStart = (_event: DragEvent) => {},
    onDelete,
  }: {
    selectedImage: SelectedImage;
    canMoveDown: boolean;
    onWidth: (width: ImageWidth) => void;
    onAlign: (align: ImageAlign) => void;
    onMove: (direction: -1 | 1) => void;
    onEditAlt: () => void;
    onReplace: () => void;
    onDragStart?: (event: DragEvent) => void;
    onDelete: () => void;
  } = $props();

  const imageWidths: ImageWidth[] = [25, 50, 75, 100];
  const imageAlignments: { value: ImageAlign; icon: IconName; labelKey: MessageKey }[] = [
    { value: 'left', icon: 'align-left', labelKey: 'editor.imageAlignLeft' },
    { value: 'center', icon: 'align-center', labelKey: 'editor.imageAlignCenter' },
    { value: 'right', icon: 'align-right', labelKey: 'editor.imageAlignRight' },
  ];

  const altLabel = $derived(
    selectedImage.attrs.alt
      ? `${t('editor.imageAlt')}: ${selectedImage.attrs.alt}`
      : t('editor.imageAlt'),
  );

  function preventToolbarBlur(event: MouseEvent) {
    event.preventDefault();
  }
</script>

<span
  class="icon-btn icon-btn-sm cursor-grab"
  role="button"
  tabindex="0"
  draggable="true"
  aria-label={t('editor.dragImage')}
  title={t('editor.dragImage')}
  ondragstart={onDragStart}
>
  <Icon name="grip" size={20} strokeWidth={4} />
</span>
<button
  type="button"
  class="icon-btn icon-btn-sm"
  aria-label={t('editor.imageMoveUp')}
  title={t('editor.imageMoveUp')}
  disabled={selectedImage.index === 0}
  onmousedown={preventToolbarBlur}
  onclick={() => onMove(-1)}
>
  <Icon name="chevron-up" size={16} />
</button>
<button
  type="button"
  class="icon-btn icon-btn-sm"
  aria-label={t('editor.imageMoveDown')}
  title={t('editor.imageMoveDown')}
  disabled={!canMoveDown}
  onmousedown={preventToolbarBlur}
  onclick={() => onMove(1)}
>
  <Icon name="chevron-down" size={16} />
</button>
<span class="mx-0.5 h-5 w-px" style="background: var(--border)" aria-hidden="true"></span>
<span class="px-1 text-[11px] font-medium" style="color: var(--text-muted)">
  {t('editor.imageSize')}
</span>
{#each imageWidths as width (width)}
  <button
    type="button"
    class="flex h-7 min-w-8 items-center justify-center rounded px-1.5 text-[11px] font-medium tabular-nums"
    style={selectedImage.attrs.width === width
      ? 'background: var(--accent); color: var(--accent-contrast); font-weight: 600'
      : 'color: var(--text-secondary)'}
    aria-label={t('editor.imageWidth', { width })}
    aria-pressed={selectedImage.attrs.width === width}
    title={t('editor.imageWidth', { width })}
    onmousedown={preventToolbarBlur}
    onclick={() => onWidth(width)}
  >
    {width}%
  </button>
{/each}
<span class="mx-0.5 h-5 w-px" style="background: var(--border)" aria-hidden="true"></span>
{#each imageAlignments as alignment (alignment.value)}
  <button
    type="button"
    class="icon-btn icon-btn-sm {selectedImage.attrs.align === alignment.value ? 'active' : ''}"
    aria-label={t(alignment.labelKey)}
    aria-pressed={selectedImage.attrs.align === alignment.value}
    title={t(alignment.labelKey)}
    onmousedown={preventToolbarBlur}
    onclick={() => onAlign(alignment.value)}
  >
    <Icon name={alignment.icon} size={16} />
  </button>
{/each}
<span class="mx-0.5 h-5 w-px" style="background: var(--border)" aria-hidden="true"></span>
<button
  type="button"
  class="icon-btn icon-btn-sm {selectedImage.attrs.alt ? 'active' : ''}"
  aria-label={t('editor.imageAlt')}
  aria-pressed={Boolean(selectedImage.attrs.alt)}
  title={altLabel}
  onmousedown={preventToolbarBlur}
  onclick={onEditAlt}
>
  <Icon name="text" size={16} />
</button>
<button
  type="button"
  class="icon-btn icon-btn-sm"
  aria-label={t('editor.imageReplace')}
  title={t('editor.imageReplace')}
  onmousedown={preventToolbarBlur}
  onclick={onReplace}
>
  <Icon name="refresh" size={16} />
</button>
<button
  type="button"
  class="icon-btn icon-btn-sm"
  aria-label={t('editor.imageDelete')}
  title={t('editor.imageDelete')}
  onmousedown={preventToolbarBlur}
  onclick={onDelete}
>
  <Icon name="trash" size={16} />
</button>
