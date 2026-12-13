<script lang="ts">
  import { Handle, Position, type NodeProps } from '@xyflow/svelte';
  import { fade } from 'svelte/transition';
  import type { PersonNodeData } from '../../layout/genealogy';

  let { data }: NodeProps & { data: PersonNodeData } = $props();

  const initials = $derived.by(() => {
    const name = (data.person.display_name || '?').trim();
    const parts = name.split(/\s+/).filter(Boolean);
    if (parts.length === 0) return '?';
    if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
    return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
  });

  const yearsLabel = $derived.by(() => {
    const birth = data.person.birth_date?.slice(0, 4);
    const death = data.person.death_date?.slice(0, 4);
    if (birth && death) return `${birth}–${death}`;
    if (birth) return `b. ${birth}`;
    if (death) return `d. ${death}`;
    return '';
  });
</script>

<div
  class="group relative flex w-[140px] flex-col items-center select-none transition-opacity {data.dimmed
    ? 'opacity-35'
    : 'opacity-100'}"
>
  <Handle id="top" type="target" position={Position.Top} class="!h-1.5 !w-1.5 !border-0 !bg-transparent" />
  <Handle id="left" type="source" position={Position.Left} style="top: 48px;" class="!h-1.5 !w-1.5 !border-0 !bg-transparent" />
  <Handle id="right" type="source" position={Position.Right} style="top: 48px;" class="!h-1.5 !w-1.5 !border-0 !bg-transparent" />
  <Handle id="bottom" type="source" position={Position.Bottom} class="!h-1.5 !w-1.5 !border-0 !bg-transparent" />

  <div class="relative">
    <button
      type="button"
      onpointerdown={(event) => event.stopPropagation()}
      onclick={() => data.onSelect?.(data.person)}
      title={data.person.display_name || 'Unnamed relative'}
      class="nodrag nopan relative flex h-24 w-24 cursor-pointer items-center justify-center overflow-hidden rounded-full bg-white shadow-sm transition hover:scale-105 focus:outline-none focus:ring-2 focus:ring-emerald-600 focus:ring-offset-2 {data.person.claimed
        ? 'border-[3px] border-emerald-600'
        : 'border-2 border-dashed border-stone-400 bg-stone-50'}"
    >
      {#if data.portraitUrl}
        {#key data.portraitUrl}
          <img
            in:fade={{ duration: 220 }}
            src={data.portraitUrl}
            alt={data.person.display_name}
            onerror={() => data.onImageError?.()}
            class="h-full w-full object-cover {data.memorial ? 'grayscale-[35%]' : ''}"
            draggable="false"
          />
        {/key}
      {:else}
        <span class="text-xl font-semibold tracking-wide text-stone-500">{initials}</span>
      {/if}
    </button>

    {#if data.memorial}
      <span
        title="In memory"
        aria-label="In memory"
        class="pointer-events-none absolute -top-0.5 -left-0.5 flex h-5 w-5 items-center justify-center rounded-full border border-stone-200 bg-white text-[10px] text-stone-500 shadow-xs"
      >
        ✦
      </span>
    {/if}

    {#if data.onAddPhoto}
      <button
        type="button"
        aria-label="Add photo for {data.person.display_name}"
        title="Add photo"
        onpointerdown={(event) => event.stopPropagation()}
        onclick={(event) => {
          event.stopPropagation();
          data.onAddPhoto?.(data.person);
        }}
        class="nodrag nopan absolute -right-1 -bottom-1 z-10 flex h-7 w-7 cursor-pointer items-center justify-center rounded-full border border-stone-200 bg-white text-sm font-bold text-stone-700 shadow-sm transition hover:border-emerald-600 hover:bg-emerald-700 hover:text-white"
      >
        +
      </button>
    {/if}
  </div>

  <div class="mt-2 w-full text-center">
    <p class="truncate text-sm font-semibold text-stone-900">
      {data.person.display_name || 'Unnamed'}
    </p>
    {#if yearsLabel}
      <p class="text-xs text-stone-500">{yearsLabel}</p>
    {:else if !data.person.claimed}
      <p class="text-[11px] text-stone-400">Placeholder</p>
    {/if}
  </div>
</div>
