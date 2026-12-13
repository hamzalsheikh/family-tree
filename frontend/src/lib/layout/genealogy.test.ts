import { describe, expect, it } from 'vitest';
import type { GraphPerson, GraphPortrait, GraphUnion, GraphUnionChild } from '../types';
import { buildGenealogyLayout } from './genealogy';

function makePerson(id: string, displayName: string, overrides: Partial<GraphPerson> = {}): GraphPerson {
  return {
    id,
    display_name: displayName,
    claimed: false,
    owned_by_me: false,
    ...overrides,
  };
}

describe('buildGenealogyLayout', () => {
  it('returns empty nodes and edges for an empty tree', () => {
    const result = buildGenealogyLayout([], [], [], []);
    expect(result.nodes).toEqual([]);
    expect(result.edges).toEqual([]);
  });

  it('places spouses side-by-side on the same row with a union junction between them', () => {
    const people = [
      makePerson('p1', 'Maya', { claimed: true }),
      makePerson('p2', 'Sam', { claimed: true }),
    ];
    const unions: GraphUnion[] = [{ id: 'u1', partner1: 'p1', partner2: 'p2' }];

    const { nodes, edges } = buildGenealogyLayout(people, unions, [], []);

    const p1 = nodes.find((n) => n.id === 'p1')!;
    const p2 = nodes.find((n) => n.id === 'p2')!;
    const unionNode = nodes.find((n) => n.id === 'union-u1')!;

    expect(p1.position.y).toBe(p2.position.y);
    expect(p1.position.x).toBeLessThan(p2.position.x);
    expect(unionNode.position.x).toBeGreaterThan(p1.position.x);
    expect(unionNode.position.x).toBeLessThan(p2.position.x);
    expect(edges).toHaveLength(2);
  });

  it('aligns multiple generations on strictly increasing rows', () => {
    const people = [
      makePerson('gp1', 'Grandma', { death_date: '2018-04-01' }),
      makePerson('gp2', 'Grandpa'),
      makePerson('parent1', 'Mom'),
      makePerson('parent2', 'Dad'),
      makePerson('child1', 'Maya', { claimed: true }),
    ];
    const unions: GraphUnion[] = [
      { id: 'u-gp', partner1: 'gp1', partner2: 'gp2' },
      { id: 'u-p', partner1: 'parent1', partner2: 'parent2' },
    ];
    const children: GraphUnionChild[] = [
      { id: 'uc1', union: 'u-gp', child: 'parent1' },
      { id: 'uc2', union: 'u-p', child: 'child1' },
    ];

    const { nodes, edges } = buildGenealogyLayout(people, unions, children, []);

    const gp1 = nodes.find((n) => n.id === 'gp1')!;
    const gp2 = nodes.find((n) => n.id === 'gp2')!;
    const parent1 = nodes.find((n) => n.id === 'parent1')!;
    const parent2 = nodes.find((n) => n.id === 'parent2')!;
    const child1 = nodes.find((n) => n.id === 'child1')!;

    expect(gp1.position.y).toBe(gp2.position.y);
    expect(parent1.position.y).toBe(parent2.position.y);
    expect(gp1.position.y).toBeLessThan(parent1.position.y);
    expect(parent1.position.y).toBeLessThan(child1.position.y);

    // Memorial flag is set when death_date is present.
    expect(gp1.type === 'person' && gp1.data.memorial).toBe(true);
    expect(child1.type === 'person' && child1.data.memorial).toBe(false);

    // 4 spouse edges + 2 union->child edges.
    expect(edges).toHaveLength(6);
  });

  it('supports single-parent unions and selects the latest chronological portrait', () => {
    const people = [makePerson('p1', 'Alex'), makePerson('c1', 'Jamie')];
    const unions: GraphUnion[] = [{ id: 'u1', partner1: 'p1' }];
    const children: GraphUnionChild[] = [{ id: 'uc1', union: 'u1', child: 'c1' }];
    const portraits: GraphPortrait[] = [
      {
        id: 'pt1',
        collection_id: 'col_portraits',
        person_id: 'p1',
        source: 'tree',
        image: 'old.jpg',
        taken_at: '1995-01-01',
        date_precision: 'year',
        uploaded_by: 'u1',
        created: '2026-01-01',
      },
      {
        id: 'pt2',
        collection_id: 'col_portraits',
        person_id: 'p1',
        source: 'album',
        image: 'recent.jpg',
        taken_at: '2024-06-15',
        date_precision: 'day',
        uploaded_by: 'u1',
        created: '2026-01-02',
      },
    ];

    const { nodes, edges } = buildGenealogyLayout(people, unions, children, portraits, {
      resolvePortraitUrl: (pt) => `/img/${pt.image}`,
    });

    const p1 = nodes.find((n) => n.id === 'p1')!;
    const c1 = nodes.find((n) => n.id === 'c1')!;
    expect(p1.position.y).toBeLessThan(c1.position.y);
    expect(p1.type === 'person' && p1.data.portraitUrl).toBe('/img/recent.jpg');
    expect(p1.type === 'person' && p1.data.portraitCount).toBe(2);
    // 1 parent->union edge + 1 union->child edge.
    expect(edges).toHaveLength(2);
  });

  it('wires onAddPhoto only for placeholders or nodes owned by the current user', () => {
    const onAddPhoto = () => {};
    const people = [
      makePerson('me', 'Me', { claimed: true, owned_by_me: true }),
      makePerson('other', 'Sibling', { claimed: true, owned_by_me: false }),
      makePerson('placeholder', 'Grandma', { claimed: false, owned_by_me: false }),
    ];

    const { nodes } = buildGenealogyLayout(people, [], [], [], { onAddPhoto });

    const me = nodes.find((n) => n.id === 'me')!;
    const other = nodes.find((n) => n.id === 'other')!;
    const placeholder = nodes.find((n) => n.id === 'placeholder')!;

    expect(me.type === 'person' && me.data.onAddPhoto).toBe(onAddPhoto);
    expect(other.type === 'person' && other.data.onAddPhoto).toBeUndefined();
    expect(placeholder.type === 'person' && placeholder.data.onAddPhoto).toBe(onAddPhoto);
  });

  it('updates node portraits, dimming, and memorial flags based on scrubberYear', () => {
    const people = [
      makePerson('gp', 'Grandma', { birth_date: '1940-01-01', death_date: '2018-01-01' }),
      makePerson('child', 'Maya', { birth_date: '2000-01-01' }),
    ];
    const portraits: GraphPortrait[] = [
      {
        id: 'pt1',
        collection_id: 'c',
        person_id: 'gp',
        source: 'tree',
        image: '1970.jpg',
        taken_at: '1970-01-01',
        date_precision: 'year',
        uploaded_by: 'u1',
        created: '2026-01-01',
      },
      {
        id: 'pt2',
        collection_id: 'c',
        person_id: 'gp',
        source: 'tree',
        image: '2010.jpg',
        taken_at: '2010-01-01',
        date_precision: 'year',
        uploaded_by: 'u1',
        created: '2026-01-02',
      },
    ];

    const at1980 = buildGenealogyLayout(people, [], [], portraits, {
      scrubberYear: 1980,
      resolvePortraitUrl: (pt) => `/img/${pt.image}`,
    });
    const gp1980 = at1980.nodes.find((n) => n.id === 'gp')!;
    const child1980 = at1980.nodes.find((n) => n.id === 'child')!;

    expect(gp1980.type === 'person' && gp1980.data.portraitUrl).toBe('/img/1970.jpg');
    expect(gp1980.type === 'person' && gp1980.data.memorial).toBe(false);
    expect(child1980.type === 'person' && child1980.data.dimmed).toBe(true);

    const at2020 = buildGenealogyLayout(people, [], [], portraits, {
      scrubberYear: 2020,
      resolvePortraitUrl: (pt) => `/img/${pt.image}`,
    });
    const gp2020 = at2020.nodes.find((n) => n.id === 'gp')!;
    const child2020 = at2020.nodes.find((n) => n.id === 'child')!;

    expect(gp2020.type === 'person' && gp2020.data.portraitUrl).toBe('/img/2010.jpg');
    expect(gp2020.type === 'person' && gp2020.data.memorial).toBe(true);
    expect(child2020.type === 'person' && child2020.data.dimmed).toBe(false);
  });
});
