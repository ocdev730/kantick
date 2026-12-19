<script lang="ts">
  import Icon from './Icon.svelte';
  import type { IconName } from './icons';

  let {
    icon,
    label,
    title = '',
    size = 18,
    small = false,
    active = false,
    disabled = false,
    class: className = '',
    onclick,
  }: {
    icon: IconName;
    label: string;
    title?: string;
    size?: number;
    small?: boolean;
    active?: boolean;
    disabled?: boolean;
    class?: string;
    onclick?: (event: MouseEvent) => void;
  } = $props();
</script>

<button
  type="button"
  class="icon-btn {small ? 'icon-btn-sm' : ''} {active ? 'active' : ''} {className}"
  aria-label={label}
  title={title || label}
  aria-pressed={active}
  {disabled}
  {onclick}
>
  <Icon name={icon} {size} />
</button>
