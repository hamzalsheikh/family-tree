<script lang="ts">
  import { useSvelteFlow } from '@xyflow/svelte';
  import type { FamilyNode } from '../../layout/genealogy';

  let {
    nodes,
    focusNodeId,
    focusTick,
  }: {
    nodes: FamilyNode[];
    focusNodeId: string | null;
    focusTick: number;
  } = $props();

  const { setCenter } = useSvelteFlow();

  $effect(() => {
    if (!focusNodeId || focusTick === 0) return;
    const target = nodes.find((n) => n.id === focusNodeId);
    if (!target) return;

    void setCenter(target.position.x + 70, target.position.y + 60, {
      zoom: 1.1,
      duration: 400,
    });
  });
</script>
