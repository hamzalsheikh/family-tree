import { describe, expect, it } from 'vitest';
import {
  filterFamilyPortraits,
  getAvailableYears,
  getPersonPortraits,
  getPersonRelationships,
  nextSlideIndex,
  prevSlideIndex,
  splitDateParts,
} from './slideshow';
import type { GraphPerson, GraphPortrait, GraphUnion, GraphUnionChild } from './types';

function makePerson(id: string, displayName: string): GraphPerson {
  return { id, display_name: displayName, claimed: false, owned_by_me: false };
}

describe('slideshow helpers', () => {
  it('wraps slide indices cleanly', () => {
    expect(nextSlideIndex(0, 3)).toBe(1);
    expect(nextSlideIndex(2, 3)).toBe(0);
    expect(prevSlideIndex(0, 3)).toBe(2);
    expect(prevSlideIndex(1, 3)).toBe(0);
    expect(nextSlideIndex(0, 0)).toBe(0);
  });

  it('filters portraits for a specific person', () => {
    const portraits: GraphPortrait[] = [
      {
        id: '1',
        collection_id: 'c',
        person_id: 'p1',
        source: 'tree',
        image: 'a.jpg',
        taken_at: '2000-01-01',
        date_precision: 'year',
        uploaded_by: 'u1',
        created: '2026-01-01',
      },
      {
        id: '2',
        collection_id: 'c',
        person_id: 'p2',
        source: 'tree',
        image: 'b.jpg',
        taken_at: '2001-01-01',
        date_precision: 'year',
        uploaded_by: 'u1',
        created: '2026-01-01',
      },
    ];
    expect(getPersonPortraits(portraits, 'p1').map((p) => p.id)).toEqual(['1']);
  });

  it('resolves parents, partners, and children for a person', () => {
    const people = [
      makePerson('mom', 'Mom'),
      makePerson('dad', 'Dad'),
      makePerson('me', 'Maya'),
      makePerson('spouse', 'Sam'),
      makePerson('kid', 'Leo'),
    ];
    const unions: GraphUnion[] = [
      { id: 'u1', partner1: 'mom', partner2: 'dad' },
      { id: 'u2', partner1: 'me', partner2: 'spouse' },
    ];
    const unionChildren: GraphUnionChild[] = [
      { id: 'uc1', union: 'u1', child: 'me' },
      { id: 'uc2', union: 'u2', child: 'kid' },
    ];

    const rels = getPersonRelationships('me', people, unions, unionChildren);
    expect(rels.parents.map((p) => p.id)).toEqual(['mom', 'dad']);
    expect(rels.partners.map((p) => p.id)).toEqual(['spouse']);
    expect(rels.children.map((p) => p.id)).toEqual(['kid']);
  });

  it('splits stored YYYY-MM-DD dates into editable parts', () => {
    expect(splitDateParts('1998-06-05', 'day')).toEqual({
      precision: 'day',
      year: '1998',
      month: '6',
      day: '5',
    });
    expect(splitDateParts('', undefined)).toEqual({
      precision: 'year',
      year: '',
      month: '1',
      day: '',
    });
  });

  it('extracts sorted unique years and filters family portraits by year', () => {
    const portraits: GraphPortrait[] = [
      {
        id: '1',
        collection_id: 'c',
        person_id: 'p1',
        source: 'tree',
        image: 'a.jpg',
        taken_at: '2014-05-01',
        date_precision: 'month',
        uploaded_by: 'u1',
        created: '2026-01-01',
      },
      {
        id: '2',
        collection_id: 'c',
        person_id: 'p2',
        source: 'album',
        image: 'b.jpg',
        taken_at: '2014-11-12',
        date_precision: 'day',
        uploaded_by: 'u2',
        created: '2026-01-02',
      },
      {
        id: '3',
        collection_id: 'c',
        person_id: 'p1',
        source: 'album',
        image: 'c.jpg',
        taken_at: '2026-01-01',
        date_precision: 'year',
        uploaded_by: 'u1',
        created: '2026-01-03',
      },
    ];

    expect(getAvailableYears(portraits)).toEqual(['2014', '2026']);
    expect(filterFamilyPortraits(portraits, 'all').map((p) => p.id)).toEqual(['1', '2', '3']);
    expect(filterFamilyPortraits(portraits, '2014').map((p) => p.id)).toEqual(['1', '2']);
    expect(filterFamilyPortraits(portraits, '2026').map((p) => p.id)).toEqual(['3']);
  });
});
