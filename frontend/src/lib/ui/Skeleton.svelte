<script lang="ts">
  let {
    class: className = '',
    height = '1rem',
    width = '100%',
  }: {
    class?: string;
    height?: string;
    width?: string;
  } = $props();
</script>

<div
  class="skeleton {className}"
  style="height: {height}; width: {width};"
  aria-hidden="true"
></div>
