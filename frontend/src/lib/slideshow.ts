import type {
  DatePrecision,
  GraphPerson,
  GraphPortrait,
  GraphUnion,
  GraphUnionChild,
} from './types';

export function getPersonPortraits(
  portraits: GraphPortrait[],
  personId: string,
): GraphPortrait[] {
  return portraits.filter((pt) => pt.person_id === personId);
}

export function getAvailableYears(portraits: GraphPortrait[]): string[] {
  const years = new Set<string>();
  for (const pt of portraits) {
    if (pt.taken_at.length >= 4) {
      years.add(pt.taken_at.slice(0, 4));
    }
  }
  return [...years].sort();
}

export function filterFamilyPortraits(
  portraits: GraphPortrait[],
  yearFilter: string,
): GraphPortrait[] {
  if (!yearFilter || yearFilter === 'all') {
    return portraits;
  }
  return portraits.filter((pt) => pt.taken_at.startsWith(yearFilter));
}

export function nextSlideIndex(current: number, total: number): number {
  if (total <= 0) return 0;
  return (current + 1) % total;
}

export function prevSlideIndex(current: number, total: number): number {
  if (total <= 0) return 0;
  return (current - 1 + total) % total;
}

export interface PersonRelationships {
  parents: GraphPerson[];
  partners: GraphPerson[];
  children: GraphPerson[];
}

export function getPersonRelationships(
  personId: string,
  people: GraphPerson[],
  unions: GraphUnion[],
  unionChildren: GraphUnionChild[],
): PersonRelationships {
  const byId = new Map<string, GraphPerson>();
  for (const p of people) {
    byId.set(p.id, p);
  }

  const unionById = new Map<string, GraphUnion>();
  for (const u of unions) {
    unionById.set(u.id, u);
  }

  const parentSet = new Map<string, GraphPerson>();
  const partnerSet = new Map<string, GraphPerson>();
  const childSet = new Map<string, GraphPerson>();

  for (const uc of unionChildren) {
    if (uc.child === personId) {
      const u = unionById.get(uc.union);
      if (!u) continue;
      for (const pid of [u.partner1, u.partner2]) {
        if (pid && pid !== personId) {
          const p = byId.get(pid);
          if (p) parentSet.set(p.id, p);
        }
      }
    }
  }

  for (const u of unions) {
    const isP1 = u.partner1 === personId;
    const isP2 = u.partner2 === personId;
    if (!isP1 && !isP2) continue;

    const partnerId = isP1 ? u.partner2 : u.partner1;
    if (partnerId) {
      const partner = byId.get(partnerId);
      if (partner) partnerSet.set(partner.id, partner);
    }

    for (const uc of unionChildren) {
      if (uc.union === u.id) {
        const child = byId.get(uc.child);
        if (child) childSet.set(child.id, child);
      }
    }
  }

  return {
    parents: [...parentSet.values()],
    partners: [...partnerSet.values()],
    children: [...childSet.values()],
  };
}

export function splitDateParts(
  date?: string,
  precision?: DatePrecision,
): { precision: DatePrecision; year: string; month: string; day: string } {
  const resolvedPrecision: DatePrecision = precision || 'year';
  if (!date) {
    return { precision: resolvedPrecision, year: '', month: '1', day: '' };
  }
  const [y = '', m = '1', d = ''] = date.split('-');
  return {
    precision: resolvedPrecision,
    year: y,
    month: String(Number(m) || 1),
    day: d ? String(Number(d) || '') : '',
  };
}
