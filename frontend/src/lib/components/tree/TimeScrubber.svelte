<script lang="ts">
  let {
    minYear,
    maxYear,
    year = $bindable(),
  }: {
    minYear: number;
    maxYear: number;
    year: number;
  } = $props();

  let playing = $state(false);
  const hasRange = $derived(maxYear > minYear);

  $effect(() => {
    if (!playing || !hasRange) return;
    const id = setInterval(() => {
      if (year >= maxYear) {
        playing = false;
      } else {
        year += 1;
      }
    }, 900);
    return () => clearInterval(id);
  });

  function togglePlay() {
    if (!hasRange) return;
    if (!playing && year >= maxYear) {
      year = minYear;
    }
    playing = !playing;
  }
</script>

<div class="border-t border-stone-200 bg-white/95 px-6 py-3 backdrop-blur-xs">
  <div class="mx-auto flex max-w-4xl items-center gap-4">
    <button
      type="button"
      disabled={!hasRange}
      onclick={togglePlay}
      aria-label={playing ? 'Pause time travel' : 'Play time travel'}
      class="flex h-9 w-20 shrink-0 items-center justify-center rounded-lg bg-emerald-700 px-3 text-xs font-medium text-white transition hover:bg-emerald-800 disabled:opacity-40"
    >
      {playing ? 'Pause' : 'Play'}
    </button>

    <div class="flex min-w-0 flex-1 items-center gap-3">
      <span class="w-11 shrink-0 text-right font-mono text-xs text-stone-500">{minYear}</span>

      <label for="time-scrubber-range" class="sr-only">Time-travel year</label>
      <input
        id="time-scrubber-range"
        type="range"
        min={minYear}
        max={maxYear}
        step={1}
        disabled={!hasRange}
        bind:value={year}
        oninput={() => {
          playing = false;
        }}
        class="h-2 w-full cursor-pointer accent-emerald-700 disabled:cursor-not-allowed disabled:opacity-40"
      />

      <span class="w-11 shrink-0 font-mono text-xs text-stone-500">{maxYear}</span>
    </div>

    <div class="flex shrink-0 items-center gap-2">
      <span class="rounded-lg bg-stone-100 px-2.5 py-1 font-mono text-sm font-semibold text-stone-900">
        {year}
      </span>

      {#if year !== maxYear}
        <button
          type="button"
          onclick={() => {
            playing = false;
            year = maxYear;
          }}
          class="rounded-md border border-stone-300 px-2.5 py-1 text-xs font-medium text-stone-700 hover:bg-stone-100"
        >
          Today
        </button>
      {/if}
    </div>
  </div>
</div>
