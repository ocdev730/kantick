<script lang="ts">
  import { parseDurationInput, formatDuration } from '../utils/duration';

  let {
    value = 0,
    onChange = (_seconds: number) => {},
    id = '',
    ariaLabel = '',
    disabled = false,
  }: {
    value?: number;
    onChange?: (seconds: number) => void;
    id?: string;
    ariaLabel?: string;
    disabled?: boolean;
  } = $props();

  // Last value emitted by this input, so prop round-trips from our own
  // onChange don't reformat the text while the user is typing.
  let lastEmitted: number | null = null;
  let textValue = $state('');

  function displayValue(seconds: number): string {
    const formatted = formatDuration(seconds, '1h 30min');
    return formatted === '0min' ? '0m' : formatted;
  }

  // Keep the text in sync when the value prop changes from outside (e.g. the
  // task being loaded into the modal after this component mounts).
  $effect(() => {
    const current = value ?? 0;
    if (current === lastEmitted) return;
    textValue = displayValue(current);
    lastEmitted = current;
  });

  function handleInput(e: Event) {
    const input = (e.target as HTMLInputElement).value;
    textValue = input;
    const parsed = parseDurationInput(input);
    if (!isNaN(parsed) && parsed >= 0) {
      lastEmitted = parsed;
      onChange(parsed);
    }
  }

  function handleBlur() {
    // Reformat on blur
    textValue = displayValue(value);
  }
</script>

<input
  id={id || undefined}
  aria-label={ariaLabel || undefined}
  type="text"
  bind:value={textValue}
  oninput={handleInput}
  onblur={handleBlur}
  placeholder="2h 30m"
  {disabled}
  class="input"
/>
