<script lang="ts">
  import Button from '../ui/Button.svelte';
  import { t } from '../i18n/index.svelte.ts';

  let {
    activeTab = 'edit',
    documentMode = false,
    readOnly = false,
    wordCount = 0,
    charCount = 0,
    saving = false,
    canSave = false,
    onStartEditing = () => {},
    onCancelEdit = () => {},
    onSave = () => {},
  }: {
    activeTab?: 'edit' | 'history' | 'time';
    documentMode?: boolean;
    readOnly?: boolean;
    wordCount?: number;
    charCount?: number;
    saving?: boolean;
    canSave?: boolean;
    onStartEditing?: () => void;
    onCancelEdit?: () => void;
    onSave?: () => void;
  } = $props();
</script>

{#if activeTab === 'edit'}
  <div
    class="flex flex-shrink-0 items-center justify-between gap-3 border-t px-4 py-3"
    style="border-color: var(--border); background: var(--bg-subtle)"
  >
    <div class="flex items-center gap-3 text-xs" style="color: var(--text-muted)">
      {#if documentMode}
        <span>
          {t('task.wordCount', { count: wordCount })} ·
          {t('task.charCount', { count: charCount })}
        </span>
        {#if readOnly}
          <span class="hidden sm:inline">{t('task.escReadOnly')}</span>
        {:else}
          <span class="hidden sm:inline">{t('task.escSave')}</span>
        {/if}
      {/if}
    </div>
    <div class="flex items-center gap-2">
      {#if readOnly}
        <Button variant="primary" icon="pencil" onclick={onStartEditing}>
          {t('common.edit')}
        </Button>
      {:else}
        <Button variant="secondary" onclick={onCancelEdit}>{t('common.cancel')}</Button>
        <Button variant="primary" icon="save" loading={saving} disabled={!canSave} onclick={onSave}>
          {saving ? t('common.saving') : t('common.save')}
        </Button>
      {/if}
    </div>
  </div>
{:else if documentMode && readOnly}
  <div
    class="flex flex-shrink-0 items-center justify-between gap-3 border-t px-4 py-3"
    style="border-color: var(--border); background: var(--bg-subtle)"
  >
    <span class="text-xs" style="color: var(--text-muted)">{t('task.escReadOnly')}</span>
    <Button variant="primary" icon="pencil" onclick={onStartEditing}>
      {t('common.edit')}
    </Button>
  </div>
{/if}
