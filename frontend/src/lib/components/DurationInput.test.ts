import { fireEvent, render } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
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

  it('shows seconds when the value has a second remainder', () => {
    const { container } = render(DurationInput, { props: { value: 3661 } });
    const input = container.querySelector('input') as HTMLInputElement;
    expect(input.value).toBe('1h 1m 1s');

    const secondsOnly = render(DurationInput, { props: { value: 45 } });
    expect((secondsOnly.container.querySelector('input') as HTMLInputElement).value).toBe('45s');
  });

  it('emits seconds when typing a duration with seconds', async () => {
    const onChange = vi.fn();
    const { container } = render(DurationInput, { props: { value: 0, onChange } });
    const input = container.querySelector('input') as HTMLInputElement;
    await fireEvent.input(input, { target: { value: '1m 30s' } });
    expect(onChange).toHaveBeenCalledWith(90);
  });
});
