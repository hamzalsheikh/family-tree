<script lang="ts">
  import { formatPartialDate, normalizePartialDate } from '../../dates';
  import { attachModalDialog } from '../../dialog';
  import { buildPortraitUrl, getFileToken, pb } from '../../pb';
  import {
    getPersonPortraits,
    getPersonRelationships,
    nextSlideIndex,
    prevSlideIndex,
    splitDateParts,
  } from '../../slideshow';
  import type {
    DatePrecision,
    GraphPerson,
    GraphPortrait,
    GraphUnion,
    GraphUnionChild,
  } from '../../types';
  import TimelineStrip from './TimelineStrip.svelte';

  let {
    person,
    people,
    unions,
    unionChildren,
    portraits,
    fileToken,
    onClose,
    onAddPhoto,
    onAddRelative,
    onSelectPerson,
    onUpdated,
  }: {
    person: GraphPerson;
    people: GraphPerson[];
    unions: GraphUnion[];
    unionChildren: GraphUnionChild[];
    portraits: GraphPortrait[];
    fileToken: string;
    onClose: () => void;
    onAddPhoto: (person: GraphPerson) => void;
    onAddRelative: (person: GraphPerson) => void;
    onSelectPerson: (person: GraphPerson) => void;
    onUpdated: () => void;
  } = $props();

  let dialogEl = $state<HTMLDialogElement | undefined>(undefined);
  let activeTab = $state<'slideshow' | 'details'>('slideshow');
  let activeIndex = $state(0);
  let playing = $state(false);
  let activeToken = $state('');
  let lastPersonId = '';
  let retriedImageId = '';

  const personPortraits = $derived(getPersonPortraits(portraits, person.id));
  const safeIndex = $derived(
    personPortraits.length > 0 ? Math.min(activeIndex, personPortraits.length - 1) : 0,
  );
  const currentPortrait = $derived(personPortraits[safeIndex] ?? null);
  const effectiveToken = $derived(activeToken || fileToken);
  const canUpload = $derived(!person.claimed || person.owned_by_me);
  const canEditDetails = $derived(!person.claimed || person.owned_by_me);
  const relationships = $derived(
    getPersonRelationships(person.id, people, unions, unionChildren),
  );

  // Editable details form state synced whenever the selected person changes.
  let editName = $state('');
  let birthPrecision = $state<DatePrecision>('year');
  let birthYear = $state('');
  let birthMonth = $state('1');
  let birthDay = $state('');
  let deathPrecision = $state<DatePrecision>('year');
  let deathYear = $state('');
  let deathMonth = $state('1');
  let deathDay = $state('');
  let savingDetails = $state(false);
  let detailsError = $state('');
  let detailsSaved = $state(false);

  $effect(() => {
    const pid = person.id;
    if (pid !== lastPersonId) {
      lastPersonId = pid;
      const list = getPersonPortraits(portraits, pid);
      activeIndex = list.length > 0 ? list.length - 1 : 0;
      playing = false;

      // Ensure a fresh file token when opening or switching to a person.
      void getFileToken().then((t) => {
        activeToken = t;
      });
    }

    editName = person.display_name;
    const b = splitDateParts(person.birth_date, person.birth_precision);
    birthPrecision = b.precision;
    birthYear = b.year;
    birthMonth = b.month;
    birthDay = b.day;

    const d = splitDateParts(person.death_date, person.death_precision);
    deathPrecision = d.precision;
    deathYear = d.year;
    deathMonth = d.month;
    deathDay = d.day;

    detailsError = '';
    detailsSaved = false;
  });

  $effect(() => {
    if (!dialogEl) return;
    return attachModalDialog(dialogEl, onClose);
  });

  $effect(() => {
    if (!playing || personPortraits.length <= 1 || activeTab !== 'slideshow') return;
    const id = setInterval(() => {
      activeIndex = nextSlideIndex(activeIndex, personPortraits.length);
    }, 3500);
    return () => clearInterval(id);
  });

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

  async function handleImageError() {
    if (!currentPortrait || retriedImageId === currentPortrait.id) return;
    retriedImageId = currentPortrait.id;
    try {
      activeToken = await getFileToken(true);
    } catch {
      // Ignore refresh error; browser already shows alt text.
    }
  }

  function goPrev() {
    playing = false;
    activeIndex = prevSlideIndex(safeIndex, personPortraits.length);
  }

  function goNext() {
    playing = false;
    activeIndex = nextSlideIndex(safeIndex, personPortraits.length);
  }

  function handleKeyDown(event: KeyboardEvent) {
    if (activeTab !== 'slideshow' || personPortraits.length <= 1) return;
    if (event.key === 'ArrowRight') {
      event.preventDefault();
      goNext();
    } else if (event.key === 'ArrowLeft') {
      event.preventDefault();
      goPrev();
    }
  }

  async function handleSaveDetails(event: SubmitEvent) {
    event.preventDefault();
    const name = editName.trim();
    if (!name) return;

    detailsError = '';
    detailsSaved = false;

    let birth: { date: string; precision: DatePrecision } | null = null;
    let death: { date: string; precision: DatePrecision } | null = null;
    try {
      birth = normalizePartialDate({
        precision: birthPrecision,
        year: birthYear,
        month: birthMonth,
        day: birthDay,
      });
      death = normalizePartialDate({
        precision: deathPrecision,
        year: deathYear,
        month: deathMonth,
        day: deathDay,
      });
    } catch (err) {
      detailsError = err instanceof Error ? err.message : 'Invalid date.';
      return;
    }

    savingDetails = true;
    try {
      const payload = {
        display_name: name,
        birth_date: birth?.date ?? '',
        birth_precision: birth?.precision ?? '',
        death_date: death?.date ?? '',
        death_precision: death?.precision ?? '',
      };

      if (person.owned_by_me && person.profile_id) {
        await pb.collection('profiles').update(person.profile_id, payload);
      } else if (!person.claimed) {
        await pb.collection('people').update(person.id, payload);
      }
      detailsSaved = true;
      onUpdated();
    } catch (err) {
      detailsError = err instanceof Error ? err.message : 'Could not save details.';
    } finally {
      savingDetails = false;
    }
  }
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<dialog
  bind:this={dialogEl}
  {...({ closedby: 'any' } as Record<string, unknown>)}
  aria-labelledby="node-slideshow-title"
  onkeydown={handleKeyDown}
  class="m-auto hidden max-h-[90vh] w-[min(92vw,48rem)] flex-col overflow-hidden rounded-2xl border border-stone-200 bg-white p-0 shadow-2xl open:flex"
>
  <header class="flex shrink-0 flex-wrap items-center justify-between gap-3 border-b border-stone-200 px-5 py-3.5">
    <div class="min-w-0">
      <div class="flex items-center gap-2">
        <h1 id="node-slideshow-title" class="truncate text-lg font-semibold text-stone-900">
          {person.display_name || 'Unnamed'}
        </h1>
        <span
          class="rounded-full px-2 py-0.5 text-[11px] font-medium {person.claimed
            ? 'bg-emerald-50 text-emerald-700'
            : 'bg-stone-100 text-stone-600'}"
        >
          {person.claimed ? 'Member' : 'Placeholder'}
        </span>
      </div>
      {#if person.birth_date || person.death_date}
        <p class="text-xs text-stone-500">
          {#if person.birth_date}
            b. {formatPartialDate(person.birth_date, person.birth_precision)}
          {/if}
          {#if person.birth_date && person.death_date}
            ·
          {/if}
          {#if person.death_date}
            d. {formatPartialDate(person.death_date, person.death_precision)}
          {/if}
        </p>
      {/if}
    </div>

    <div class="flex items-center gap-2">
      <div class="grid grid-cols-2 rounded-lg bg-stone-100 p-0.5 text-xs font-medium">
        <button
          type="button"
          onclick={() => (activeTab = 'slideshow')}
          class="rounded-md px-2.5 py-1 transition {activeTab === 'slideshow'
            ? 'bg-white text-stone-900 shadow-xs'
            : 'text-stone-600 hover:text-stone-900'}"
        >
          Slideshow ({personPortraits.length})
        </button>
        <button
          type="button"
          onclick={() => (activeTab = 'details')}
          class="rounded-md px-2.5 py-1 transition {activeTab === 'details'
            ? 'bg-white text-stone-900 shadow-xs'
            : 'text-stone-600 hover:text-stone-900'}"
        >
          Details
        </button>
      </div>

      {#if canUpload}
        <button
          type="button"
          onclick={() => onAddPhoto(person)}
          class="rounded-lg bg-emerald-700 px-3 py-1.5 text-xs font-medium text-white hover:bg-emerald-800"
        >
          + Add Photo
        </button>
      {/if}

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

  {#if activeTab === 'slideshow'}
    {#if currentPortrait}
      <div class="relative flex h-[52vh] min-h-[260px] w-full shrink-0 items-center justify-center overflow-hidden bg-stone-950 px-14 py-4">
        {#if personPortraits.length > 1}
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
              alt={currentPortrait.caption || person.display_name}
              onerror={handleImageError}
              class="h-full w-full rounded-lg object-contain"
            />
          {/key}
        {/if}

        {#if personPortraits.length > 1}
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
            {formatPartialDate(currentPortrait.taken_at, currentPortrait.date_precision)}
            {#if currentPortrait.caption}
              <span class="font-normal text-stone-600"> — {currentPortrait.caption}</span>
            {/if}
          </p>
          <p class="text-[11px] text-stone-400">
            {currentPortrait.source === 'album' ? 'Shared from personal album' : 'Tree placeholder photo'}
            · {safeIndex + 1} of {personPortraits.length}
          </p>
        </div>

        {#if personPortraits.length > 1}
          <button
            type="button"
            onclick={() => (playing = !playing)}
            class="rounded-lg border border-stone-300 px-3 py-1.5 text-xs font-medium text-stone-700 hover:bg-stone-100"
          >
            {playing ? 'Pause' : 'Play'}
          </button>
        {/if}
      </div>

      <TimelineStrip
        portraits={personPortraits}
        fileToken={effectiveToken}
        activeIndex={safeIndex}
        onSelect={(idx) => {
          playing = false;
          activeIndex = idx;
        }}
      />
    {:else}
      <div class="flex flex-1 flex-col items-center justify-center gap-3 px-6 py-16 text-center">
        <p class="text-sm text-stone-500">No portraits for {person.display_name} yet.</p>
        {#if canUpload}
          <button
            type="button"
            onclick={() => onAddPhoto(person)}
            class="rounded-lg bg-emerald-700 px-4 py-2 text-sm font-medium text-white hover:bg-emerald-800"
          >
            + Add First Photo
          </button>
        {/if}
      </div>
    {/if}
  {:else}
    <div class="flex-1 space-y-6 overflow-y-auto p-6">
      <section class="space-y-3">
        <div class="flex items-center justify-between">
          <h2 class="text-sm font-semibold text-stone-900">Relationships</h2>
          <button
            type="button"
            onclick={() => onAddRelative(person)}
            class="rounded-lg border border-stone-300 px-3 py-1 text-xs font-medium text-stone-700 hover:bg-stone-100"
          >
            + Add Relative
          </button>
        </div>

        <div class="grid gap-3 sm:grid-cols-3">
          {#each [
            { label: 'Parents', list: relationships.parents },
            { label: 'Partners', list: relationships.partners },
            { label: 'Children', list: relationships.children },
          ] as group (group.label)}
            <div class="rounded-xl border border-stone-200 bg-stone-50 p-3">
              <p class="text-xs font-semibold uppercase tracking-wide text-stone-500">{group.label}</p>
              {#if group.list.length === 0}
                <p class="mt-1.5 text-xs text-stone-400">None recorded</p>
              {:else}
                <ul class="mt-1.5 space-y-1">
                  {#each group.list as rel (rel.id)}
                    <li>
                      <button
                        type="button"
                        onclick={() => onSelectPerson(rel)}
                        class="text-xs font-medium text-emerald-700 hover:underline"
                      >
                        {rel.display_name || 'Unnamed'}
                      </button>
                    </li>
                  {/each}
                </ul>
              {/if}
            </div>
          {/each}
        </div>
      </section>

      <section class="border-t border-stone-200 pt-5">
        <h2 class="text-sm font-semibold text-stone-900">Profile Details</h2>
        {#if !canEditDetails}
          <p class="mt-1 text-xs text-stone-500">
            This person manages their own profile details.
          </p>
        {:else}
          <form class="mt-3 space-y-4" onsubmit={handleSaveDetails}>
            <div>
              <label for="edit-person-name" class="block text-xs font-medium text-stone-700">Name</label>
              <input
                id="edit-person-name"
                type="text"
                required
                bind:value={editName}
                class="mt-1 block w-full rounded-lg border border-stone-300 px-3 py-2 text-sm focus:border-emerald-600 focus:outline-none focus:ring-2 focus:ring-emerald-600/20"
              />
            </div>

            <div class="grid gap-4 sm:grid-cols-2">
              <div class="space-y-1.5">
                <div class="flex items-center justify-between">
                  <label for="edit-birth-year" class="text-xs font-medium text-stone-700">Birth date</label>
                  <select
                    aria-label="Birth date precision"
                    bind:value={birthPrecision}
                    class="rounded border border-stone-300 bg-white px-1.5 py-0.5 text-xs"
                  >
                    <option value="year">Year</option>
                    <option value="month">Month</option>
                    <option value="day">Day</option>
                  </select>
                </div>
                <div class="grid grid-cols-3 gap-1.5">
                  <input
                    id="edit-birth-year"
                    type="text"
                    inputmode="numeric"
                    maxlength={4}
                    bind:value={birthYear}
                    placeholder="YYYY"
                    class="rounded-lg border border-stone-300 px-2.5 py-1.5 text-sm"
                  />
                  {#if birthPrecision === 'month' || birthPrecision === 'day'}
                    <input
                      aria-label="Birth month"
                      type="text"
                      inputmode="numeric"
                      maxlength={2}
                      bind:value={birthMonth}
                      placeholder="MM"
                      class="rounded-lg border border-stone-300 px-2.5 py-1.5 text-sm"
                    />
                  {/if}
                  {#if birthPrecision === 'day'}
                    <input
                      aria-label="Birth day"
                      type="text"
                      inputmode="numeric"
                      maxlength={2}
                      bind:value={birthDay}
                      placeholder="DD"
                      class="rounded-lg border border-stone-300 px-2.5 py-1.5 text-sm"
                    />
                  {/if}
                </div>
              </div>

              <div class="space-y-1.5">
                <div class="flex items-center justify-between">
                  <label for="edit-death-year" class="text-xs font-medium text-stone-700">Death date</label>
                  <select
                    aria-label="Death date precision"
                    bind:value={deathPrecision}
                    class="rounded border border-stone-300 bg-white px-1.5 py-0.5 text-xs"
                  >
                    <option value="year">Year</option>
                    <option value="month">Month</option>
                    <option value="day">Day</option>
                  </select>
                </div>
                <div class="grid grid-cols-3 gap-1.5">
                  <input
                    id="edit-death-year"
                    type="text"
                    inputmode="numeric"
                    maxlength={4}
                    bind:value={deathYear}
                    placeholder="YYYY"
                    class="rounded-lg border border-stone-300 px-2.5 py-1.5 text-sm"
                  />
                  {#if deathPrecision === 'month' || deathPrecision === 'day'}
                    <input
                      aria-label="Death month"
                      type="text"
                      inputmode="numeric"
                      maxlength={2}
                      bind:value={deathMonth}
                      placeholder="MM"
                      class="rounded-lg border border-stone-300 px-2.5 py-1.5 text-sm"
                    />
                  {/if}
                  {#if deathPrecision === 'day'}
                    <input
                      aria-label="Death day"
                      type="text"
                      inputmode="numeric"
                      maxlength={2}
                      bind:value={deathDay}
                      placeholder="DD"
                      class="rounded-lg border border-stone-300 px-2.5 py-1.5 text-sm"
                    />
                  {/if}
                </div>
              </div>
            </div>

            {#if detailsError}
              <p role="alert" class="rounded-lg bg-red-50 px-3 py-2 text-xs text-red-700">
                {detailsError}
              </p>
            {/if}
            {#if detailsSaved}
              <p class="text-xs font-medium text-emerald-700">Saved!</p>
            {/if}

            <button
              type="submit"
              disabled={savingDetails}
              class="rounded-lg bg-emerald-700 px-4 py-2 text-sm font-medium text-white hover:bg-emerald-800 disabled:opacity-50"
            >
              {savingDetails ? 'Saving...' : 'Save Details'}
            </button>
          </form>
        {/if}
      </section>
    </div>
  {/if}
</dialog>
