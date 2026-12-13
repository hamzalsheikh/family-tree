import { describe, expect, it } from 'vitest';
import { indexSharesByPortrait } from './album';

describe('indexSharesByPortrait', () => {
  it('groups share IDs by portrait and tree', () => {
    const map = indexSharesByPortrait([
      { id: 'sh1', portrait: 'pt1', tree: 't1' },
      { id: 'sh2', portrait: 'pt1', tree: 't2' },
      { id: 'sh3', portrait: 'pt2', tree: 't1' },
    ]);

    expect(map.get('pt1')?.get('t1')).toBe('sh1');
    expect(map.get('pt1')?.get('t2')).toBe('sh2');
    expect(map.get('pt2')?.get('t1')).toBe('sh3');
    expect(map.get('pt2')?.get('t2')).toBeUndefined();
  });
});
