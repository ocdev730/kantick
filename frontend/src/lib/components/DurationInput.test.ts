import { render } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import DurationInput from './DurationInput.svelte';

describe('DurationInput', () => {
  it('shows the formatted initial value', () => {
    const { container } = render(DurationInput, { props: { value: 7200 } });
    const input = container.querySelector('input') as HTMLInputElement;
    expect(input.value).toBe('2h');
  });

  it('syncs the text when the value prop changes after mount', async () => {
    // Regression: the modal mounts the input with 0 and sets the task's
    // duration on the next effect, so the input must follow external changes.
    const { container, rerender } = render(DurationInput, { props: { value: 0 } });
    const input = container.querySelector('input') as HTMLInputElement;
    expect(input.value).toBe('0m');

    await rerender({ value: 7200 });
    expect(input.value).toBe('2h');
  });
});
