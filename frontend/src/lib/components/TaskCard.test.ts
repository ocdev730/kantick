import { render } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import TaskCard from './TaskCard.svelte';

const baseTask = {
  id: 1,
  title: 'Tarea corta',
  category_id: 1,
  category_name: 'Sin categoría',
  category_color: '#000000',
  start_date: '2026-12-16',
  end_date: '2026-12-16',
  total_seconds: 0,
  daily_avg: 0,
};

function renderCard(title: string) {
  return render(TaskCard, { props: { task: { ...baseTask, title } } });
}

describe('TaskCard', () => {
  it('shows short titles untouched', () => {
    const { container } = renderCard('Tarea corta');
    const heading = container.querySelector('h3') as HTMLElement;
    expect(heading.textContent).toBe('Tarea corta');
    expect(heading.textContent).not.toContain('...');
  });

  it('truncates titles longer than 40 characters', () => {
    const longTitle = 'A'.repeat(40) + 'B';
    const { container } = renderCard(longTitle);
    const heading = container.querySelector('h3') as HTMLElement;
    expect(heading.textContent).toBe('A'.repeat(40) + '...');
    expect(heading.textContent).not.toContain(longTitle);
  });

  it('wraps the title instead of clamping it to two lines', () => {
    const { container } = renderCard('A'.repeat(41));
    const heading = container.querySelector('h3') as HTMLElement;
    expect(heading.classList.contains('break-words')).toBe(true);
    expect(heading.classList.contains('line-clamp-2')).toBe(false);
  });
});
