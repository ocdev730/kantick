/**
 * Truncate a string to a maximum number of code points, appending an ellipsis.
 * Counting code points (not UTF-16 units) keeps emoji and accents intact.
 */
export function truncateText(value: string, maxChars: number, ellipsis = '…'): string {
  const chars = Array.from(value);
  if (chars.length <= maxChars) return value;
  const clipped = chars.slice(0, maxChars).join('');
  const trimmed = clipped.trimEnd();
  return `${trimmed || clipped}${ellipsis}`;
}
