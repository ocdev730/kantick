/**
 * Deep equality for plain JSON payloads returned by the backend bindings.
 * Used to skip reactive updates when a refresh returns unchanged data, which
 * avoids unnecessary re-renders and visible flicker.
 */
export function jsonEqual(a: unknown, b: unknown): boolean {
  return JSON.stringify(a) === JSON.stringify(b);
}
