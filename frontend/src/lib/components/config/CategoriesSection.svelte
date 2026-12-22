<script lang="ts">
  import { onMount, tick } from 'svelte';
  import * as App from '../../../../bindings/task-todo/app';
  import * as models from '../../../../bindings/task-todo/internal/models';
  import { toastError, toastSuccess } from '../../stores/toasts.svelte.ts';
  import ConfirmDialog from '../ConfirmDialog.svelte';
  import Modal from '../../ui/Modal.svelte';
  import Button from '../../ui/Button.svelte';
  import Icon from '../../ui/Icon.svelte';
  import IconButton from '../../ui/IconButton.svelte';
  import IconPicker from '../../ui/IconPicker.svelte';
  import { errorMessage } from '../../utils/errors';
  import { t } from '../../i18n/index.svelte.ts';

  let categories = $state<models.Category[]>([]);
  let editingCategory = $state<models.Category | null>(null);
  let showingCategoryForm = $state(false);
  let categoryFormName = $state('');
  let categoryFormColor = $state('#3B82F6');
  let categoryFormIcon = $state('📋');
  let categoryDeleteTarget = $state<models.Category | null>(null);
  let categoryNameInput = $state<HTMLInputElement | undefined>();

  onMount(() => {
    void loadCategories();
  });

  async function loadCategories() {
    try {
      categories = await App.GetCategories();
    } catch (e) {
      console.error('Error loading categories:', e);
    }
  }

  function openNewCategory() {
    editingCategory = null;
    categoryFormName = '';
    categoryFormColor = '#3B82F6';
    categoryFormIcon = '📋';
    showingCategoryForm = true;
    tick().then(() => {
      if (showingCategoryForm) categoryNameInput?.focus();
    });
  }

  function openEditCategory(cat: models.Category) {
    editingCategory = cat;
    categoryFormName = cat.name;
    categoryFormColor = cat.color || '#3B82F6';
    categoryFormIcon = cat.icon || '📋';
    showingCategoryForm = true;
    tick().then(() => {
      if (showingCategoryForm) categoryNameInput?.focus();
    });
  }

  async function saveCategory() {
    if (!categoryFormName.trim()) return;
    try {
      if (editingCategory) {
        await App.UpdateCategory(
          editingCategory.id,
          categoryFormName.trim(),
          categoryFormColor,
          categoryFormIcon,
        );
      } else {
        await App.CreateCategory(categoryFormName.trim(), categoryFormColor, categoryFormIcon);
      }
      showingCategoryForm = false;
      await loadCategories();
      toastSuccess(editingCategory ? t('toast.categoryUpdated') : t('toast.categoryCreated'));
    } catch (e) {
      console.error('Error saving category:', e);
      toastError(t('toast.saveCategoryError', { message: errorMessage(e) }));
    }
  }

  function confirmDeleteCategory(cat: models.Category) {
    categoryDeleteTarget = cat;
  }

  async function deleteCategory() {
    if (!categoryDeleteTarget) return;
    try {
      await App.DeleteCategory(categoryDeleteTarget.id);
      categoryDeleteTarget = null;
      await loadCategories();
      toastSuccess(t('toast.categoryDeleted'));
    } catch (e) {
      console.error('Error deleting category:', e);
      toastError(t('toast.deleteCategoryError', { message: errorMessage(e) }));
      categoryDeleteTarget = null;
    }
  }
</script>

<div>
  <div class="flex items-center justify-between mb-4">
    <h2 class="text-lg font-semibold" style="color: var(--text)">
      {t('config.categoriesTitle')}
    </h2>
    <button class="btn btn-primary btn-sm" onclick={openNewCategory}>
      <Icon name="plus" size={14} />
      {t('config.newCategory')}
    </button>
  </div>

  {#if categories.length === 0}
    <p class="text-sm" style="color: var(--text-muted)">{t('config.noCategories')}</p>
  {:else}
    <div class="space-y-2">
      {#each categories as cat (cat.id)}
        <div class="card flex items-center gap-3 p-3">
          <!-- Color dot + icon -->
          <span
            class="inline-block w-4 h-4 rounded-full flex-shrink-0"
            style="background-color: {cat.color || '#ccc'}"
          ></span>
          <span class="text-lg">{cat.icon}</span>

          <!-- Name -->
          <div class="flex-1 min-w-0">
            <p class="text-sm font-medium" style="color: var(--text)">{cat.name}</p>
          </div>

          <!-- Buttons -->
          <IconButton
            icon="pencil"
            label={t('config.editCategory')}
            small
            onclick={() => openEditCategory(cat)}
          />
          <IconButton
            icon="trash"
            label={t('config.deleteCategory')}
            small
            disabled={cat.id === 1}
            onclick={() => cat.id !== 1 && confirmDeleteCategory(cat)}
          />
        </div>
      {/each}
    </div>
  {/if}

  <!-- Category form modal -->
  <Modal
    open={showingCategoryForm}
    onClose={() => (showingCategoryForm = false)}
    size="md"
    ariaLabelledBy="cat-form-title"
    autofocusSelector="#cat-name"
  >
    <div
      class="flex items-center justify-between border-b px-5 py-4"
      style="border-color: var(--border)"
    >
      <h3 id="cat-form-title" class="text-base font-semibold">
        {editingCategory ? t('config.editCategory') : t('config.newCategory')}
      </h3>
      <IconButton
        icon="x"
        label={t('common.close')}
        onclick={() => (showingCategoryForm = false)}
      />
    </div>

    <div class="scroll-area space-y-4 p-5">
      <div>
        <label for="cat-name" class="mb-1 block text-sm font-medium">{t('common.name')}</label>
        <input
          id="cat-name"
          type="text"
          bind:this={categoryNameInput}
          bind:value={categoryFormName}
          placeholder={t('config.categoryName')}
          class="input"
        />
      </div>
      <div>
        <label for="cat-color" class="mb-1 block text-sm font-medium">
          {t('common.color')}
        </label>
        <div class="flex items-center gap-2">
          <input
            type="color"
            bind:value={categoryFormColor}
            aria-label={t('config.pickColor')}
            class="h-9 w-10 cursor-pointer rounded border p-0.5"
            style="border-color: var(--border-strong)"
          />
          <input
            id="cat-color"
            type="text"
            bind:value={categoryFormColor}
            class="input flex-1 font-mono"
          />
        </div>
      </div>
      <div>
        <span class="mb-1 block text-sm font-medium">{t('config.categoryIcon')}</span>
        <div class="mb-2 flex items-center gap-3">
          <span
            class="flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-lg border text-2xl"
            style="border-color: var(--border); background: var(--bg-subtle)"
            aria-hidden="true"
          >
            {categoryFormIcon || '📋'}
          </span>
          <div class="min-w-0 flex-1">
            <label
              for="cat-icon"
              class="mb-1 block text-xs font-medium"
              style="color: var(--text-muted)"
            >
              {t('config.customIcon')}
            </label>
            <input
              id="cat-icon"
              type="text"
              bind:value={categoryFormIcon}
              placeholder="📋"
              maxlength={8}
              class="input"
            />
          </div>
        </div>
        <p class="mb-1.5 text-xs" style="color: var(--text-muted)">
          {t('config.iconBoardHint')}
        </p>
        <IconPicker value={categoryFormIcon} onSelect={(emoji) => (categoryFormIcon = emoji)} />
      </div>
    </div>

    <div
      class="flex justify-end gap-2 border-t px-5 py-4"
      style="border-color: var(--border); background: var(--bg-subtle)"
    >
      <Button variant="secondary" onclick={() => (showingCategoryForm = false)}>
        {t('common.cancel')}
      </Button>
      <Button variant="primary" onclick={saveCategory} disabled={!categoryFormName.trim()}>
        {editingCategory ? t('common.save') : t('config.newCategory')}
      </Button>
    </div>
  </Modal>

  <!-- Category delete confirmation -->
  <ConfirmDialog
    open={categoryDeleteTarget !== null}
    title={t('confirm.deleteCategoryTitle')}
    message={categoryDeleteTarget
      ? t('confirm.deleteCategory', { name: categoryDeleteTarget.name })
      : ''}
    confirmText={t('confirm.yes')}
    danger={true}
    onConfirm={deleteCategory}
    onCancel={() => (categoryDeleteTarget = null)}
  />
</div>
