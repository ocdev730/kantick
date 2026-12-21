import { describe, it, expect } from 'vitest';
import {
  formatClock,
  formatDuration,
  formatHours,
  parseDurationInput,
  dailyAverage,
} from './duration';

describe('formatDuration', () => {
  it('formats as "Xh Ymin" for format "1h 30min"', () => {
    expect(formatDuration(9000, '1h 30min')).toBe('2h 30min');
  });

  it('formats zero as 0m across formats', () => {
    expect(formatDuration(0, '1h 30min')).toBe('0m');
    expect(formatDuration(0, '90min')).toBe('0m');
  });

  it('formats exact hours', () => {
    expect(formatDuration(7200, '1h 30min')).toBe('2h');
  });

  it('formats minutes-only', () => {
    expect(formatDuration(2700, '1h 30min')).toBe('45min');
  });

  it('rounds seconds to the nearest minute', () => {
    expect(formatDuration(3599, '1h 30min')).toBe('1h');
    expect(formatDuration(30, '90min')).toBe('1min');
    expect(formatDuration(20, '90min')).toBe('0m');
  });

  it('formats as "H:MM" for format "1:30"', () => {
    expect(formatDuration(9000, '1:30')).toBe('2:30');
  });

  it('formats as "Xh" for format "1.5h"', () => {
    expect(formatDuration(9000, '1.5h')).toBe('2.5h');
  });

  it('formats as "Xmin" for format "90min"', () => {
    expect(formatDuration(9000, '90min')).toBe('150min');
  });

  it('formats as "HH:MM:SS" for format "1:30:45"', () => {
    expect(formatDuration(3661, '1:30:45')).toBe('01:01:01');
    expect(formatDuration(0, '1:30:45')).toBe('00:00:00');
    expect(formatDuration(-5, '1:30:45')).toBe('00:00:00');
    expect(formatDuration(59.6, '1:30:45')).toBe('00:01:00');
  });

  it('defaults to "1h 30min" format for unknown format', () => {
    expect(formatDuration(9000, 'unknown')).toBe('2h 30min');
  });

  it('handles large values', () => {
    expect(formatDuration(604800, '1h 30min')).toBe('168h');
  });
});

describe('formatHours', () => {
  it('formats decimal hours using the chosen duration format', () => {
    expect(formatHours(2.5, '1h 30min')).toBe('2h 30min');
    expect(formatHours(2.5, '1:30')).toBe('2:30');
    expect(formatHours(2.5, '1.5h')).toBe('2.5h');
    expect(formatHours(2.5, '90min')).toBe('150min');
    expect(formatHours(1.5, '1:30:45')).toBe('01:30:00');
    expect(formatHours(0, '1:30:45')).toBe('00:00:00');
  });
});

describe('formatClock', () => {
  it('formats HH:MM:SS with padding', () => {
    expect(formatClock(0)).toBe('00:00:00');
    expect(formatClock(61)).toBe('00:01:01');
    expect(formatClock(3661)).toBe('01:01:01');
  });

  it('never shows negative values', () => {
    expect(formatClock(-5)).toBe('00:00:00');
  });
});

describe('parseDurationInput', () => {
  it('parses "2h 30m" to 9000 seconds', () => {
    expect(parseDurationInput('2h 30m')).toBe(9000);
  });

  it('parses "1h" to 3600 seconds', () => {
    expect(parseDurationInput('1h')).toBe(3600);
  });

  it('parses "45m" to 2700 seconds', () => {
    expect(parseDurationInput('45m')).toBe(2700);
  });

  it('parses "2.5h" to 9000 seconds', () => {
    expect(parseDurationInput('2.5h')).toBe(9000);
  });

  it('parses "0h 0m" to 0', () => {
    expect(parseDurationInput('0h 0m')).toBe(0);
  });

  it('returns NaN for invalid input', () => {
    expect(parseDurationInput('abc')).toBeNaN();
  });

  it('returns NaN for empty string', () => {
    expect(parseDurationInput('')).toBeNaN();
  });

  it('parses "90min" to 5400 seconds', () => {
    expect(parseDurationInput('90min')).toBe(5400);
  });

  it('parses "1:30" to 5400 seconds', () => {
    expect(parseDurationInput('1:30')).toBe(5400);
  });

  it('parses seconds formats', () => {
    expect(parseDurationInput('45s')).toBe(45);
    expect(parseDurationInput('90s')).toBe(90);
    expect(parseDurationInput('1m 30s')).toBe(90);
    expect(parseDurationInput('2h 30m 15s')).toBe(9015);
    expect(parseDurationInput('1:30:45')).toBe(5445);
    expect(parseDurationInput('00:01:30')).toBe(90);
    expect(parseDurationInput('0s')).toBe(0);
  });
});

describe('dailyAverage', () => {
  it('calculates daily average from total seconds and date range', () => {
    expect(dailyAverage(90000, '2025-06-01', '2025-06-05')).toBeCloseTo(5, 1);
  });

  it('returns 1 for same day with one hour', () => {
    expect(dailyAverage(3600, '2025-06-01', '2025-06-01')).toBe(1);
  });

  it('returns 0 for zero seconds', () => {
    expect(dailyAverage(0, '2025-06-01', '2025-06-05')).toBe(0);
  });
});
