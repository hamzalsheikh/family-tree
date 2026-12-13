<script lang="ts">
  import {
    Background,
    BackgroundVariant,
    Controls,
    MiniMap,
    SvelteFlow,
    type Edge,
    type NodeTypes,
  } from '@xyflow/svelte';
  import '@xyflow/svelte/dist/style.css';
  import type { FamilyNode } from '../../layout/genealogy';
  import CanvasFocusController from './CanvasFocusController.svelte';
  import PersonNode from './PersonNode.svelte';
  import UnionNode from './UnionNode.svelte';

  let {
    nodes,
    edges,
    focusNodeId = null,
    focusTick = 0,
  }: {
    nodes: FamilyNode[];
    edges: Edge[];
    focusNodeId?: string | null;
    focusTick?: number;
  } = $props();

  const nodeTypes: NodeTypes = {
    person: PersonNode,
    union: UnionNode,
  };

  let flowNodes = $state.raw<FamilyNode[]>([]);
  let flowEdges = $state.raw<Edge[]>([]);

  $effect(() => {
    flowNodes = nodes;
    flowEdges = edges;
  });
</script>

<div class="h-full w-full">
  <SvelteFlow
    bind:nodes={flowNodes}
    bind:edges={flowEdges}
    {nodeTypes}
    fitView
    fitViewOptions={{ padding: 0.25 }}
    nodesDraggable={false}
    nodesConnectable={false}
    elementsSelectable={false}
    minZoom={0.25}
    maxZoom={2}
    proOptions={{ hideAttribution: true }}
  >
    <Background variant={BackgroundVariant.Dots} gap={24} size={1.2} />
    <Controls showLock={false} />
    <MiniMap pannable zoomable />
    <CanvasFocusController nodes={flowNodes} {focusNodeId} {focusTick} />
  </SvelteFlow>
</div>
