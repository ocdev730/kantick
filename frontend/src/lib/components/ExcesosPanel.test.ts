import { render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import ExcesosPanel from './ExcesosPanel.svelte';

const excessDays = [
  { date: '2026-12-08', total_hours: 8.5, excess_hours: 0.5 },
  { date: '2026-12-17', total_hours: 9, excess_hours: 1 },
];

describe('ExcesosPanel', () => {
  it('shows the daily limit without duplicating the unit', () => {
    render(ExcesosPanel, { props: { excessDays, hoursPerDay: 8 } });
    expect(screen.getByText(/Límite de 8h\/día/)).toBeTruthy();
    expect(document.body.textContent).not.toContain('8hh');
  });

  it('shows fractional daily limits', () => {
    render(ExcesosPanel, { props: { excessDays, hoursPerDay: 7.5 } });
    expect(screen.getByText(/Límite de 7\.5h\/día/)).toBeTruthy();
  });

  it('formats the accumulated total and the days table', () => {
    render(ExcesosPanel, { props: { excessDays, hoursPerDay: 8 } });
    expect(screen.getByText('1.5h')).toBeTruthy();
    expect(screen.getByText('8.5h')).toBeTruthy();
    expect(screen.getByText('9.0h')).toBeTruthy();
    expect(screen.getByText('+0.5h')).toBeTruthy();
    expect(screen.getByText('+1.0h')).toBeTruthy();
  });
});
