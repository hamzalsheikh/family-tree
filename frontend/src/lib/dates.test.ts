import { describe, expect, it } from 'vitest';
import { formatPartialDate, normalizePartialDate } from './dates';

describe('normalizePartialDate', () => {
  it('returns null when year is empty', () => {
    expect(normalizePartialDate({ precision: 'year', year: '' })).toBeNull();
  });

  it('normalizes year, month, and day precisions cleanly', () => {
    expect(normalizePartialDate({ precision: 'year', year: '1998' })).toEqual({
      date: '1998-01-01',
      precision: 'year',
    });
    expect(normalizePartialDate({ precision: 'month', year: '1998', month: '6' })).toEqual({
      date: '1998-06-01',
      precision: 'month',
    });
    expect(normalizePartialDate({ precision: 'day', year: '1998', month: '6', day: '15' })).toEqual({
      date: '1998-06-15',
      precision: 'day',
    });
  });

  it('rejects invalid dates like Feb 30', () => {
    expect(() =>
      normalizePartialDate({ precision: 'day', year: '2024', month: '2', day: '30' }),
    ).toThrow(/valid day/i);
  });
});

describe('formatPartialDate', () => {
  it('formats dates according to precision without timezone shifts', () => {
    expect(formatPartialDate('1998-01-01', 'year')).toBe('1998');
    expect(formatPartialDate('1998-06-01', 'month')).toBe('Jun 1998');
    expect(formatPartialDate('1998-06-05', 'day')).toBe('Jun 5, 1998');
  });
});
