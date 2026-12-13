<script lang="ts">
  import { formatPartialDate } from '../../dates';
  import { buildPortraitUrl } from '../../pb';
  import type { GraphPortrait } from '../../types';

  let {
    portraits,
    fileToken,
    activeIndex,
    onSelect,
  }: {
    portraits: GraphPortrait[];
    fileToken: string;
    activeIndex: number;
    onSelect: (index: number) => void;
  } = $props();
</script>

{#if portraits.length > 0}
  <div
    class="flex shrink-0 gap-2.5 overflow-x-auto border-t border-stone-200 bg-stone-50 px-5 py-3"
    role="tablist"
    aria-label="Chronological portrait timeline"
  >
    {#each portraits as pt, index (pt.id)}
      {@const thumbUrl = fileToken
        ? buildPortraitUrl(
            { id: pt.id, collectionId: pt.collection_id, collectionName: 'portraits' },
            pt.image,
            fileToken,
            '256x256t',
          )
        : ''}
      <button
        type="button"
        role="tab"
        aria-selected={index === activeIndex}
        onclick={() => onSelect(index)}
        class="group flex w-20 shrink-0 flex-col items-center gap-1 rounded-xl p-1 transition {index ===
        activeIndex
          ? 'bg-emerald-50 ring-2 ring-emerald-600'
          : 'opacity-70 hover:bg-stone-100 hover:opacity-100'}"
      >
        <div class="h-14 w-14 overflow-hidden rounded-lg bg-stone-200">
          {#if thumbUrl}
            <img
              src={thumbUrl}
              alt={pt.caption || formatPartialDate(pt.taken_at, pt.date_precision)}
              class="h-full w-full object-cover"
            />
          {/if}
        </div>
        <span class="w-full truncate text-center text-[11px] font-medium text-stone-700">
          {formatPartialDate(pt.taken_at, pt.date_precision)}
        </span>
      </button>
    {/each}
  </div>
{/if}
