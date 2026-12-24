<script lang="ts">
  import Icon from '../lib/ui/Icon.svelte';
  import { t } from '../lib/i18n/index.svelte.ts';
  import ColumnsSection from '../lib/components/config/ColumnsSection.svelte';
  import CategoriesSection from '../lib/components/config/CategoriesSection.svelte';
  import PreferencesSection from '../lib/components/config/PreferencesSection.svelte';
  import AppearanceSection from '../lib/components/config/AppearanceSection.svelte';
  import AboutSection from '../lib/components/config/AboutSection.svelte';
  import { getRefreshRevision } from '../lib/stores/refresh.svelte.ts';

  type SectionTab = 'columns' | 'categories' | 'appearance' | 'settings' | 'about';
  let activeSection = $state<SectionTab>('columns');

  const TABS = [
    { id: 'columns' as const, key: 'config.tabColumns' as const, icon: 'board' as const },
    { id: 'categories' as const, key: 'config.tabCategories' as const, icon: 'tag' as const },
    { id: 'appearance' as const, key: 'config.tabAppearance' as const, icon: 'sun' as const },
    { id: 'settings' as const, key: 'config.tabPreferences' as const, icon: 'settings' as const },
    { id: 'about' as const, key: 'config.tabAbout' as const, icon: 'info' as const },
  ];
</script>

<div class="scroll-area page h-full">
  <div class="mx-auto w-full max-w-3xl">
    <div class="page-header">
      <div>
        <h1 class="page-title"><Icon name="settings" size={22} /> {t('config.title')}</h1>
        <p class="page-subtitle">{t('config.subtitle')}</p>
      </div>
    </div>

    <!-- Section tabs -->
    <div class="segmented mb-6">
      {#each TABS as tab (tab.id)}
        <button
          class="segment {activeSection === tab.id ? 'active' : ''}"
          onclick={() => (activeSection = tab.id)}
        >
          <Icon name={tab.icon} size={15} />
          {t(tab.key)}
        </button>
      {/each}
    </div>

    {#key `${activeSection}-${getRefreshRevision()}`}
      {#if activeSection === 'columns'}
        <ColumnsSection />
      {:else if activeSection === 'categories'}
        <CategoriesSection />
      {:else if activeSection === 'settings'}
        <PreferencesSection />
      {:else if activeSection === 'appearance'}
        <AppearanceSection />
      {:else if activeSection === 'about'}
        <AboutSection />
      {/if}
    {/key}
  </div>
</div>
