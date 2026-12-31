import { ApiError } from '../lib/api';
import { fileUrl, type Asset, type Party } from '../lib/types';

/** What people read when a request fails. The server's own message is never shown. */
export function errorText(e: unknown): string {
  switch (e instanceof ApiError ? e.status : 0) {
    case 400:
      return "That photo couldn't be read. Please try another one.";
    case 409:
      return "You've already added the maximum number of declarations.";
    case 410:
      return 'This wall is closed.';
    case 413:
      return 'That photo is too large.';
    case 429:
      return 'Please wait a moment and try again.';
    default:
      return 'Something went wrong. Please try again.';
  }
}

/** The smaller copy for the grid; the dialog and the big screen show the full photo. */
export const smallUrl = (code: string, file?: string) => (file ? `${fileUrl(code, file)}?size=small` : '');

export const NO_WALL = "This wall doesn't exist.";

export const statusOf = (e: unknown) => (e instanceof ApiError ? e.status : 0);

export const cardAlt = (c: Asset) =>
  c.meta.text || `Handwritten declaration${c.meta.nickname ? ` by ${c.meta.nickname}` : ''}`;

/** A card's theme; one the wall no longer has counts as none. */
export const themeOf = (c: Asset, party: Party | null) =>
  c.meta.theme && party?.themes.includes(c.meta.theme) ? c.meta.theme : '';

/** A steady tilt within ±2°, so a card hangs the same way on every visit. */
export function tilt(id: string): string {
  let h = 0;
  for (const ch of id) h = (h * 31 + ch.charCodeAt(0)) >>> 0;
  return `${(h % 401) / 100 - 2}deg`;
}
