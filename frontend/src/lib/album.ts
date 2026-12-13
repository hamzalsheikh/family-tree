export interface PortraitShareRecord {
  id: string;
  portrait: string;
  tree: string;
}

/** Groups `portrait_shares` records into a Map<portraitId, Map<treeId, shareId>> for O(1) lookup. */
export function indexSharesByPortrait(
  shares: PortraitShareRecord[],
): Map<string, Map<string, string>> {
  const byPortrait = new Map<string, Map<string, string>>();
  for (const sh of shares) {
    let treeMap = byPortrait.get(sh.portrait);
    if (!treeMap) {
      treeMap = new Map<string, string>();
      byPortrait.set(sh.portrait, treeMap);
    }
    treeMap.set(sh.tree, sh.id);
  }
  return byPortrait;
}
