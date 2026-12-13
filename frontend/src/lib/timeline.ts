import type { GraphPerson, GraphPortrait } from './types';

export interface YearBounds {
  minYear: number;
  maxYear: number;
}

function parseYear(date?: string): number | null {
  if (!date || date.length < 4) return null;
  const year = Number(date.slice(0, 4));
  if (!Number.isInteger(year) || year < 1000 || year > 9999) return null;
  return year;
}

export function computeTreeYearBounds(
  people: GraphPerson[],
  portraits: GraphPortrait[],
  currentYear = new Date().getFullYear(),
): YearBounds {
  let minYear = currentYear;

  for (const p of people) {
    const birth = parseYear(p.birth_date);
    if (birth !== null && birth < minYear) minYear = birth;
    const death = parseYear(p.death_date);
    if (death !== null && death < minYear) minYear = death;
  }

  for (const pt of portraits) {
    const taken = parseYear(pt.taken_at);
    if (taken !== null && taken < minYear) minYear = taken;
  }

  return { minYear, maxYear: currentYear };
}

export function cutoffDateForYear(year: number): string {
  return `${String(year).padStart(4, '0')}-12-31`;
}

export interface PersonTimeState {
  portrait: GraphPortrait | null;
  unborn: boolean;
  memorial: boolean;
}

export function resolvePersonAtYear(
  person: GraphPerson,
  personPortraits: GraphPortrait[],
  year: number,
): PersonTimeState {
  const cutoff = cutoffDateForYear(year);

  const unborn = Boolean(person.birth_date && person.birth_date > cutoff);
  const memorial = Boolean(person.death_date && person.death_date <= cutoff);

  let latest: GraphPortrait | null = null;
  for (const pt of personPortraits) {
    if (pt.taken_at <= cutoff) {
      latest = pt;
    }
  }

  return { portrait: latest, unborn, memorial };
}
