import type { Edge, Node } from '@xyflow/svelte';
import { resolvePersonAtYear } from '../timeline';
import type { GraphPerson, GraphPortrait, GraphUnion, GraphUnionChild } from '../types';

export interface PersonNodeData extends Record<string, unknown> {
  person: GraphPerson;
  portraitUrl: string | null;
  portraitCount: number;
  dimmed: boolean;
  memorial: boolean;
  onSelect?: (person: GraphPerson) => void;
  onAddPhoto?: (person: GraphPerson) => void;
  onImageError?: () => void;
}

export interface UnionNodeData extends Record<string, unknown> {
  unionId: string;
}

export type FamilyNode = Node<PersonNodeData, 'person'> | Node<UnionNodeData, 'union'>;

export interface LayoutOptions {
  scrubberYear?: number;
  resolvePortraitUrl?: (portrait: GraphPortrait) => string;
  onSelectPerson?: (person: GraphPerson) => void;
  onAddPhoto?: (person: GraphPerson) => void;
  onImageError?: () => void;
}

const NODE_W = 140;
const COUPLE_GAP = 48;
const UNIT_GAP = 72;
const ROW_GAP = 220;
const AVATAR_CENTER_Y = 48;

export function buildGenealogyLayout(
  people: GraphPerson[],
  unions: GraphUnion[],
  unionChildren: GraphUnionChild[],
  portraits: GraphPortrait[],
  options: LayoutOptions = {},
): { nodes: FamilyNode[]; edges: Edge[] } {
  if (people.length === 0) {
    return { nodes: [], edges: [] };
  }

  const personById = new Map<string, GraphPerson>();
  for (const p of people) {
    personById.set(p.id, p);
  }

  // Group portraits by person (already sorted chronologically by backend).
  const portraitsByPerson = new Map<string, GraphPortrait[]>();
  for (const pt of portraits) {
    const list = portraitsByPerson.get(pt.person_id) ?? [];
    list.push(pt);
    portraitsByPerson.set(pt.person_id, list);
  }

  // Build adjacency for generation assignment: partner (delta 0), child (delta +1), parent (delta -1).
  const neighbors = new Map<string, Array<{ id: string; delta: number }>>();
  const addEdge = (a: string, b: string, delta: number) => {
    if (!personById.has(a) || !personById.has(b) || a === b) return;
    const list = neighbors.get(a) ?? [];
    list.push({ id: b, delta });
    neighbors.set(a, list);
  };

  const unionById = new Map<string, GraphUnion>();
  for (const u of unions) {
    unionById.set(u.id, u);
    if (u.partner1 && u.partner2) {
      addEdge(u.partner1, u.partner2, 0);
      addEdge(u.partner2, u.partner1, 0);
    }
  }

  const parentsOfChild = new Map<string, string[]>();
  for (const uc of unionChildren) {
    const u = unionById.get(uc.union);
    if (!u) continue;
    const parentIds = [u.partner1, u.partner2].filter((id): id is string => Boolean(id));
    for (const pid of parentIds) {
      addEdge(pid, uc.child, 1);
      addEdge(uc.child, pid, -1);
    }
    const existing = parentsOfChild.get(uc.child) ?? [];
    existing.push(...parentIds);
    parentsOfChild.set(uc.child, existing);
  }

  // BFS to assign generational rows across all connected components.
  const gen = new Map<string, number>();
  for (const p of people) {
    if (gen.has(p.id)) continue;
    gen.set(p.id, 0);
    const queue = [p.id];
    while (queue.length > 0) {
      const curr = queue.shift()!;
      const currGen = gen.get(curr)!;
      for (const next of neighbors.get(curr) ?? []) {
        if (!gen.has(next.id)) {
          gen.set(next.id, currGen + next.delta);
          queue.push(next.id);
        }
      }
    }
  }

  let minGen = Infinity;
  let maxGen = -Infinity;
  for (const g of gen.values()) {
    if (g < minGen) minGen = g;
    if (g > maxGen) maxGen = g;
  }

  // Group people into rows.
  const rows = new Map<number, GraphPerson[]>();
  for (const p of people) {
    const rowIdx = (gen.get(p.id) ?? 0) - minGen;
    const list = rows.get(rowIdx) ?? [];
    list.push(p);
    rows.set(rowIdx, list);
  }

  // Map each person to their same-row partners so couples are placed adjacent.
  const partnersByPerson = new Map<string, string[]>();
  for (const u of unions) {
    if (u.partner1 && u.partner2 && gen.get(u.partner1) === gen.get(u.partner2)) {
      const a = partnersByPerson.get(u.partner1) ?? [];
      if (!a.includes(u.partner2)) a.push(u.partner2);
      partnersByPerson.set(u.partner1, a);

      const b = partnersByPerson.get(u.partner2) ?? [];
      if (!b.includes(u.partner1)) b.push(u.partner1);
      partnersByPerson.set(u.partner2, b);
    }
  }

  const personPos = new Map<string, { x: number; y: number }>();
  const rowCount = maxGen - minGen + 1;

  for (let r = 0; r < rowCount; r++) {
    const rowPeople = rows.get(r) ?? [];
    if (rowPeople.length === 0) continue;

    // Group partners into horizontal units.
    const visited = new Set<string>();
    const units: string[][] = [];

    for (const p of rowPeople) {
      if (visited.has(p.id)) continue;
      const unit: string[] = [];
      const queue = [p.id];
      visited.add(p.id);
      while (queue.length > 0) {
        const curr = queue.shift()!;
        unit.push(curr);
        for (const partnerId of partnersByPerson.get(curr) ?? []) {
          if (!visited.has(partnerId)) {
            visited.add(partnerId);
            queue.push(partnerId);
          }
        }
      }
      units.push(unit);
    }

    // Order units by average parent X position from upper rows so children align beneath parents.
    const unitBarycenter = (unit: string[]): number => {
      const parentXs: number[] = [];
      for (const pid of unit) {
        for (const parentId of parentsOfChild.get(pid) ?? []) {
          const pos = personPos.get(parentId);
          if (pos) parentXs.push(pos.x);
        }
      }
      if (parentXs.length === 0) return Number.MAX_SAFE_INTEGER;
      return parentXs.reduce((sum, x) => sum + x, 0) / parentXs.length;
    };

    units.sort((a, b) => unitBarycenter(a) - unitBarycenter(b));

    // Calculate total row width and center around x = 0.
    const unitWidths = units.map((u) => u.length * NODE_W + (u.length - 1) * COUPLE_GAP);
    const totalWidth =
      unitWidths.reduce((sum, w) => sum + w, 0) + Math.max(0, units.length - 1) * UNIT_GAP;

    let cursorX = -totalWidth / 2;
    const y = r * ROW_GAP;

    units.forEach((unit, idx) => {
      unit.forEach((personId, memberIdx) => {
        const x = cursorX + memberIdx * (NODE_W + COUPLE_GAP);
        personPos.set(personId, { x, y });
      });
      cursorX += unitWidths[idx] + UNIT_GAP;
    });
  }

  const nodes: FamilyNode[] = [];
  const edges: Edge[] = [];

  for (const p of people) {
    const pos = personPos.get(p.id) ?? { x: 0, y: 0 };
    const personPortraits = portraitsByPerson.get(p.id) ?? [];

    let chosenPortrait: GraphPortrait | null;
    let dimmed = false;
    let memorial = Boolean(p.death_date);

    if (options.scrubberYear !== undefined) {
      const state = resolvePersonAtYear(p, personPortraits, options.scrubberYear);
      chosenPortrait = state.portrait;
      dimmed = state.unborn;
      memorial = state.memorial;
    } else {
      chosenPortrait = personPortraits.length > 0 ? personPortraits[personPortraits.length - 1] : null;
    }

    const portraitUrl =
      chosenPortrait && options.resolvePortraitUrl
        ? options.resolvePortraitUrl(chosenPortrait)
        : null;

    nodes.push({
      id: p.id,
      type: 'person',
      position: pos,
      draggable: false,
      data: {
        person: p,
        portraitUrl,
        portraitCount: personPortraits.length,
        dimmed,
        memorial,
        onSelect: options.onSelectPerson,
        onAddPhoto:
          !p.claimed || p.owned_by_me ? options.onAddPhoto : undefined,
        onImageError: options.onImageError,
      },
    });
  }

  // Create union junction nodes and edges for spouses + children.
  for (const u of unions) {
    const pos1 = personPos.get(u.partner1);
    if (!pos1) continue;
    const pos2 = u.partner2 ? personPos.get(u.partner2) : undefined;

    const unionNodeId = `union-${u.id}`;
    let ux: number;
    let uy: number;

    if (pos2) {
      const leftPos = pos1.x <= pos2.x ? pos1 : pos2;
      const rightPos = pos1.x <= pos2.x ? pos2 : pos1;
      const leftId = pos1.x <= pos2.x ? u.partner1 : u.partner2!;
      const rightId = pos1.x <= pos2.x ? u.partner2! : u.partner1;

      ux = (leftPos.x + NODE_W + rightPos.x) / 2 - 4;
      uy = leftPos.y + AVATAR_CENTER_Y - 4;

      edges.push(
        {
          id: `e-${leftId}-${unionNodeId}`,
          source: leftId,
          sourceHandle: 'right',
          target: unionNodeId,
          targetHandle: 'left',
          type: 'straight',
          style: 'stroke: #a8a29e; stroke-width: 2px;',
        },
        {
          id: `e-${rightId}-${unionNodeId}`,
          source: rightId,
          sourceHandle: 'left',
          target: unionNodeId,
          targetHandle: 'right',
          type: 'straight',
          style: 'stroke: #a8a29e; stroke-width: 2px;',
        },
      );
    } else {
      ux = pos1.x + NODE_W / 2 - 4;
      uy = pos1.y + 152;

      edges.push({
        id: `e-${u.partner1}-${unionNodeId}`,
        source: u.partner1,
        sourceHandle: 'bottom',
        target: unionNodeId,
        targetHandle: 'top',
        type: 'straight',
        style: 'stroke: #a8a29e; stroke-width: 2px;',
      });
    }

    nodes.push({
      id: unionNodeId,
      type: 'union',
      position: { x: ux, y: uy },
      draggable: false,
      selectable: false,
      data: { unionId: u.id },
    });
  }

  for (const uc of unionChildren) {
    if (!unionById.has(uc.union) || !personPos.has(uc.child)) continue;
    edges.push({
      id: `e-union-${uc.union}-child-${uc.child}`,
      source: `union-${uc.union}`,
      sourceHandle: 'bottom',
      target: uc.child,
      targetHandle: 'top',
      type: 'smoothstep',
      style: 'stroke: #a8a29e; stroke-width: 2px;',
    });
  }

  return { nodes, edges };
}
