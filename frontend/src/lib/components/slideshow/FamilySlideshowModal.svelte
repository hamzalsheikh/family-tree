<script lang="ts">
  import { formatPartialDate } from '../../dates';
  import { attachModalDialog } from '../../dialog';
  import { buildPortraitUrl, getFileToken } from '../../pb';
  import {
    filterFamilyPortraits,
    getAvailableYears,
    nextSlideIndex,
    prevSlideIndex,
  } from '../../slideshow';
  import type { GraphPerson, GraphPortrait } from '../../types';
  import TimelineStrip from './TimelineStrip.svelte';

  let {
    treeName,
    people,
    portraits,
    fileToken,
    onClose,
  }: {
    treeName: string;
    people: GraphPerson[];
    portraits: GraphPortrait[];
    fileToken: string;
    onClose: () => void;
  } = $props();

  let dialogEl = $state<HTMLDialogElement | undefined>(undefined);
  let yearFilter = $state('all');
  let activeIndex = $state(0);
  let playing = $state(false);
  let activeToken = $state('');
  let retriedImageId = '';

  const personById = $derived(new Map(people.map((p) => [p.id, p])));
  const availableYears = $derived(getAvailableYears(portraits));
  const filteredPortraits = $derived(filterFamilyPortraits(portraits, yearFilter));
  const safeIndex = $derived(
    filteredPortraits.length > 0 ? Math.min(activeIndex, filteredPortraits.length - 1) : 0,
  );
  const currentPortrait = $derived(filteredPortraits[safeIndex] ?? null);
  const currentPerson = $derived(
    currentPortrait ? (personById.get(currentPortrait.person_id) ?? null) : null,
  );
  const effectiveToken = $derived(activeToken || fileToken);

  const fullImageUrl = $derived(
    currentPortrait && effectiveToken
      ? buildPortraitUrl(
          {
            id: currentPortrait.id,
            collectionId: currentPortrait.collection_id,
            collectionName: 'portraits',
          },
          currentPortrait.image,
          effectiveToken,
        )
      : '',
  );

  $effect(() => {
    if (!dialogEl) return;
    void getFileToken().then((t) => {
      activeToken = t;
    });
    return attachModalDialog(dialogEl, onClose);
  });

  $effect(() => {
    if (!playing || filteredPortraits.length <= 1) return;
    const id = setInterval(() => {
      activeIndex = nextSlideIndex(safeIndex, filteredPortraits.length);
    }, 3500);
    return () => clearInterval(id);
  });

  async function handleImageError() {
    if (!currentPortrait || retriedImageId === currentPortrait.id) return;
    retriedImageId = currentPortrait.id;
    try {
      activeToken = await getFileToken(true);
    } catch {
      // Ignore refresh error; browser already displays alt text.
    }
  }

  function goPrev() {
    playing = false;
    activeIndex = prevSlideIndex(safeIndex, filteredPortraits.length);
  }

  function goNext() {
    playing = false;
    activeIndex = nextSlideIndex(safeIndex, filteredPortraits.length);
  }

  function handleKeyDown(event: KeyboardEvent) {
    if (filteredPortraits.length <= 1) return;
    if (event.key === 'ArrowRight') {
      event.preventDefault();
      goNext();
    } else if (event.key === 'ArrowLeft') {
      event.preventDefault();
      goPrev();
    }
  }
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<dialog
  bind:this={dialogEl}
  {...({ closedby: 'any' } as Record<string, unknown>)}
  aria-labelledby="family-slideshow-title"
  onkeydown={handleKeyDown}
  class="m-auto hidden max-h-[92vh] w-[min(94vw,56rem)] flex-col overflow-hidden rounded-2xl border border-stone-200 bg-white p-0 shadow-2xl open:flex"
>
  <header class="flex shrink-0 flex-wrap items-center justify-between gap-3 border-b border-stone-200 px-5 py-3.5">
    <div class="min-w-0">
      <h1 id="family-slideshow-title" class="truncate text-lg font-semibold text-stone-900">
        {treeName} — Family Slideshow
      </h1>
      <p class="text-xs text-stone-500">
        {filteredPortraits.length} {filteredPortraits.length === 1 ? 'portrait' : 'portraits'}
        {#if yearFilter !== 'all'}
          in {yearFilter}
        {/if}
      </p>
    </div>

    <div class="flex items-center gap-2">
      <label for="family-slideshow-year" class="sr-only">Filter by year</label>
      <select
        id="family-slideshow-year"
        bind:value={yearFilter}
        onchange={() => {
          playing = false;
          activeIndex = 0;
        }}
        class="rounded-lg border border-stone-300 bg-white px-2.5 py-1.5 text-xs font-medium text-stone-700"
      >
        <option value="all">All years ({portraits.length})</option>
        {#each availableYears as yr (yr)}
          <option value={yr}>{yr}</option>
        {/each}
      </select>

      <button
        type="button"
        onclick={() => dialogEl?.close()}
        aria-label="Close dialog"
        class="rounded-md px-2 py-1 text-lg leading-none text-stone-500 hover:bg-stone-100"
      >
        ×
      </button>
    </div>
  </header>

  {#if currentPortrait}
    <div class="relative flex h-[56vh] min-h-[260px] w-full shrink-0 items-center justify-center overflow-hidden bg-stone-950 px-14 py-4">
      {#if filteredPortraits.length > 1}
        <button
          type="button"
          onclick={goPrev}
          aria-label="Previous portrait"
          class="absolute left-3 z-10 flex h-10 w-10 cursor-pointer items-center justify-center rounded-full bg-white/20 text-xl text-white backdrop-blur-xs transition hover:bg-white/35"
        >
          ‹
        </button>
      {/if}

      {#if fullImageUrl}
        {#key currentPortrait.id + ':' + effectiveToken}
          <img
            src={fullImageUrl}
            alt={currentPortrait.caption || currentPerson?.display_name || 'Family portrait'}
            onerror={handleImageError}
            class="h-full w-full rounded-lg object-contain"
          />
        {/key}
      {/if}

      {#if filteredPortraits.length > 1}
        <button
          type="button"
          onclick={goNext}
          aria-label="Next portrait"
          class="absolute right-3 z-10 flex h-10 w-10 cursor-pointer items-center justify-center rounded-full bg-white/20 text-xl text-white backdrop-blur-xs transition hover:bg-white/35"
        >
          ›
        </button>
      {/if}
    </div>

    <div class="flex shrink-0 flex-wrap items-center justify-between gap-3 border-t border-stone-200 bg-white px-5 py-2.5">
      <div class="min-w-0">
        <p class="text-sm font-semibold text-stone-900">
          {currentPerson?.display_name || 'Family member'}
          <span class="font-normal text-stone-500">
            · {formatPartialDate(currentPortrait.taken_at, currentPortrait.date_precision)}
          </span>
        </p>
        {#if currentPortrait.caption}
          <p class="text-xs text-stone-600">{currentPortrait.caption}</p>
        {/if}
        <p class="text-[11px] text-stone-400">
          {safeIndex + 1} of {filteredPortraits.length}
        </p>
      </div>

      {#if filteredPortraits.length > 1}
        <button
          type="button"
          onclick={() => (playing = !playing)}
          class="rounded-lg bg-emerald-700 px-3.5 py-1.5 text-xs font-medium text-white hover:bg-emerald-800"
        >
          {playing ? 'Pause' : 'Play'}
        </button>
      {/if}
    </div>

    <TimelineStrip
      portraits={filteredPortraits}
      fileToken={effectiveToken}
      activeIndex={safeIndex}
      onSelect={(idx) => {
        playing = false;
        activeIndex = idx;
      }}
    />
  {:else}
    <div class="flex flex-1 items-center justify-center px-6 py-16 text-center">
      <p class="text-sm text-stone-500">No portraits to display for this selection.</p>
    </div>
  {/if}
</dialog>
