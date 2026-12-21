/**
 * Format a duration in seconds into a human-readable string.
 * @param totalSeconds - Total seconds to format
 * @param format - Duration format key (e.g. "1h 30min", "1:30", "1.5h", "90min")
 * @returns Formatted duration string (minute precision)
 */
export function formatDuration(totalSeconds: number, format: string): string {
  // Clock format keeps seconds and must not collapse to "0m" under a minute.
  if (format === '1:30:45') return formatClock(Math.max(0, Math.round(totalSeconds || 0)));
  const totalMinutes = Math.round((totalSeconds || 0) / 60);
  if (totalMinutes === 0) return '0m';
  const hours = Math.floor(totalMinutes / 60);
  const minutes = totalMinutes % 60;

  switch (format) {
    case '1:30':
      return `${hours}:${String(minutes).padStart(2, '0')}`;
    case '1.5h':
      return `${(totalMinutes / 60).toFixed(1).replace(/\.0$/, '')}h`;
    case '90min':
      return `${totalMinutes}min`;
    case '1h 30min':
    default:
      if (hours === 0) return `${minutes}min`;
      if (minutes === 0) return `${hours}h`;
      return `${hours}h ${minutes}min`;
  }
}

/**
 * Format an hours value (e.g. metrics) using one of the duration formats.
 * @param hours - Hours as a decimal number
 * @param format - Duration format key
 * @returns Formatted duration string
 */
export function formatHours(hours: number, format: string): string {
  return formatDuration(Math.round((hours || 0) * 3600), format);
}

/**
 * Format a duration in seconds as a running clock (`HH:MM:SS`).
 * @param totalSeconds - Total seconds to format
 * @returns Clock string with hours, minutes and seconds
 */
export function formatClock(totalSeconds: number): string {
  const safe = Math.max(0, Math.floor(totalSeconds || 0));
  const hours = Math.floor(safe / 3600);
  const minutes = Math.floor((safe % 3600) / 60);
  const seconds = safe % 60;
  const pad = (value: number): string => String(value).padStart(2, '0');
  return `${pad(hours)}:${pad(minutes)}:${pad(seconds)}`;
}

/**
 * Parse a human-readable duration input into seconds.
 * Accepts formats like "2h 30m 15s", "1h", "45m", "90s", "2.5h", "1:30", "1:30:45", "90min".
 * @param input - Duration string
 * @returns Total seconds, or NaN if unparseable
 */
export function parseDurationInput(input: string): number {
  const trimmed = input.trim().toLowerCase();
  if (!trimmed) return NaN;

  // Try "H:MM:SS" format
  const clockMatch = trimmed.match(/^(\d+):(\d{1,2}):(\d{1,2})$/);
  if (clockMatch) {
    return (
      parseInt(clockMatch[1], 10) * 3600 +
      parseInt(clockMatch[2], 10) * 60 +
      parseInt(clockMatch[3], 10)
    );
  }

  // Try "H:MM" format
  const colonMatch = trimmed.match(/^(\d+):(\d{1,2})$/);
  if (colonMatch) {
    return parseInt(colonMatch[1], 10) * 3600 + parseInt(colonMatch[2], 10) * 60;
  }

  // Try "Xh Ym Zs" or "Xh" or "Ym" or "Zs" or "X.Yh" formats
  const hRegex = /(\d+(?:\.\d+)?)\s*h/;
  const mRegex = /(\d+)\s*m(?:in)?/;
  const sRegex = /(\d+)\s*s(?:ec)?/;
  const hMatch = trimmed.match(hRegex);
  const mMatch = trimmed.match(mRegex);
  const sMatch = trimmed.match(sRegex);

  if (hMatch || mMatch || sMatch) {
    let total = 0;
    if (hMatch) {
      total += parseFloat(hMatch[1]) * 3600;
    }
    if (mMatch) {
      total += parseInt(mMatch[1], 10) * 60;
    }
    if (sMatch) {
      total += parseInt(sMatch[1], 10);
    }
    return total;
  }

  // Try just "90min" or "90m" alone
  const justMin = trimmed.match(/^(\d+)\s*m(?:in)?$/);
  if (justMin) {
    return parseInt(justMin[1], 10) * 60;
  }

  return NaN;
}

/**
 * Calculate the daily average hours from total seconds and the date range.
 * @param totalSeconds - Total seconds for the task
 * @param startDate - Start date string (YYYY-MM-DD)
 * @param endDate - End date string (YYYY-MM-DD)
 * @returns Daily average in hours
 */
export function dailyAverage(totalSeconds: number, startDate: string, endDate: string): number {
  if (totalSeconds === 0) return 0;
  const start = new Date(startDate.slice(0, 10));
  const end = new Date(endDate.slice(0, 10));
  const diffTime = end.getTime() - start.getTime();
  const days = Math.floor(diffTime / (1000 * 60 * 60 * 24)) + 1;
  if (days <= 0) return totalSeconds / 3600;
  return totalSeconds / 3600 / days;
}
