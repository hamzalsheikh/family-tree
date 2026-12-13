import { describe, expect, it } from 'vitest';
import { computeTreeYearBounds, cutoffDateForYear, resolvePersonAtYear } from './timeline';
import type { GraphPerson, GraphPortrait } from './types';

function makePerson(id: string, overrides: Partial<GraphPerson> = {}): GraphPerson {
  return {
    id,
    display_name: 'Person',
    claimed: false,
    owned_by_me: false,
    ...overrides,
  };
}

function makePortrait(id: string, takenAt: string): GraphPortrait {
  return {
    id,
    collection_id: 'col',
    person_id: 'p1',
    source: 'album',
    image: `${id}.jpg`,
    taken_at: takenAt,
    date_precision: 'year',
    uploaded_by: 'u1',
    created: '2026-01-01',
  };
}

describe('computeTreeYearBounds', () => {
  it('defaults to currentYear when no dates exist', () => {
    expect(computeTreeYearBounds([makePerson('p1')], [], 2026)).toEqual({
      minYear: 2026,
      maxYear: 2026,
    });
  });

  it('finds the earliest birth, death, or portrait year', () => {
    const people = [
      makePerson('p1', { birth_date: '1950-05-01' }),
      makePerson('p2', { birth_date: '1988-01-01' }),
    ];
    const portraits = [makePortrait('pt1', '1942-01-01')];
    expect(computeTreeYearBounds(people, portraits, 2026)).toEqual({
      minYear: 1942,
      maxYear: 2026,
    });
  });
});

describe('resolvePersonAtYear', () => {
  const portraits = [makePortrait('pt1', '1998-01-01'), makePortrait('pt2', '2015-06-10')];

  it('marks person as unborn before birth_date and picks no future portraits', () => {
    const person = makePerson('p1', { birth_date: '1995-03-10' });
    const state = resolvePersonAtYear(person, portraits, 1990);
    expect(state.unborn).toBe(true);
    expect(state.memorial).toBe(false);
    expect(state.portrait).toBeNull();
  });

  it('selects the latest portrait on or before YYYY-12-31', () => {
    const person = makePerson('p1', { birth_date: '1995-03-10' });
    expect(cutoffDateForYear(1998)).toBe('1998-12-31');
    expect(resolvePersonAtYear(person, portraits, 1998).portrait?.id).toBe('pt1');
    expect(resolvePersonAtYear(person, portraits, 2014).portrait?.id).toBe('pt1');
    expect(resolvePersonAtYear(person, portraits, 2015).portrait?.id).toBe('pt2');
  });

  it('marks memorial state only once scrubber reaches or passes death_date', () => {
    const person = makePerson('p1', { birth_date: '1940-01-01', death_date: '2018-04-01' });
    expect(resolvePersonAtYear(person, portraits, 2017).memorial).toBe(false);
    expect(resolvePersonAtYear(person, portraits, 2018).memorial).toBe(true);
    expect(resolvePersonAtYear(person, portraits, 2026).memorial).toBe(true);
  });

  it('never dims a person without a recorded birth_date', () => {
    const person = makePerson('p1');
    expect(resolvePersonAtYear(person, [], 1900).unborn).toBe(false);
  });
});
