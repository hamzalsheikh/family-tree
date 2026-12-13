import type { DatePrecision } from './types';

export interface PartialDateInput {
  precision: DatePrecision;
  year: string;
  month?: string;
  day?: string;
}

const MONTH_NAMES = [
  'Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun',
  'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec',
];

/**
 * Normalizes a year / month / day input into a YYYY-MM-DD text string paired with precision.
 * Returns null if the year is blank; throws an Error if values are out of range.
 */
export function normalizePartialDate(
  input: PartialDateInput,
): { date: string; precision: DatePrecision } | null {
  const yearStr = input.year.trim();
  if (!yearStr) {
    return null;
  }

  const year = Number(yearStr);
  if (!Number.isInteger(year) || year < 1000 || year > 9999) {
    throw new Error('Enter a 4-digit year.');
  }

  const yyyy = String(year).padStart(4, '0');
  if (input.precision === 'year') {
    return { date: `${yyyy}-01-01`, precision: 'year' };
  }

  const month = Number((input.month ?? '').trim());
  if (!Number.isInteger(month) || month < 1 || month > 12) {
    throw new Error('Select a valid month (1–12).');
  }
  const mm = String(month).padStart(2, '0');

  if (input.precision === 'month') {
    return { date: `${yyyy}-${mm}-01`, precision: 'month' };
  }

  const day = Number((input.day ?? '').trim());
  const maxDay = new Date(Date.UTC(year, month, 0)).getUTCDate();
  if (!Number.isInteger(day) || day < 1 || day > maxDay) {
    throw new Error(`Enter a valid day (1–${maxDay}).`);
  }
  const dd = String(day).padStart(2, '0');

  return { date: `${yyyy}-${mm}-${dd}`, precision: 'day' };
}

/** Formats a stored YYYY-MM-DD text date according to its precision without timezone shifts. */
export function formatPartialDate(date?: string, precision?: DatePrecision): string {
  if (!date) return '';
  const parts = date.split('-');
  if (parts.length < 1) return date;

  const year = parts[0];
  if (!precision || precision === 'year' || parts.length < 2) {
    return year;
  }

  const monthIdx = Number(parts[1]) - 1;
  const monthLabel = MONTH_NAMES[monthIdx] ?? parts[1];
  if (precision === 'month' || parts.length < 3) {
    return `${monthLabel} ${year}`;
  }

  const day = Number(parts[2]);
  return `${monthLabel} ${day}, ${year}`;
}
