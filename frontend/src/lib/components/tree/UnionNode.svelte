<script lang="ts">
  import { Handle, Position, type NodeProps } from '@xyflow/svelte';

  let _props: NodeProps = $props();
</script>

<div class="relative h-2 w-2 rounded-full bg-stone-400">
  <Handle id="top" type="target" position={Position.Top} class="!h-1 !w-1 !border-0 !bg-transparent" />
  <Handle id="left" type="target" position={Position.Left} class="!h-1 !w-1 !border-0 !bg-transparent" />
  <Handle id="right" type="target" position={Position.Right} class="!h-1 !w-1 !border-0 !bg-transparent" />
  <Handle id="bottom" type="source" position={Position.Bottom} class="!h-1 !w-1 !border-0 !bg-transparent" />
</div>
