<script lang="ts">
  import { ICONS, type IconName } from './icons';

  let {
    name,
    size = 18,
    strokeWidth = 1.8,
    class: className = '',
  }: {
    name: IconName;
    size?: number;
    strokeWidth?: number;
    class?: string;
  } = $props();

  const d = $derived(ICONS[name] ?? '');
</script>

<svg
  xmlns="http://www.w3.org/2000/svg"
  width={size}
  height={size}
  viewBox="0 0 24 24"
  fill="none"
  stroke="currentColor"
  stroke-width={strokeWidth}
  stroke-linecap="round"
  stroke-linejoin="round"
  class="flex-shrink-0 {className}"
  aria-hidden="true"
>
  <path {d} />
</svg>
