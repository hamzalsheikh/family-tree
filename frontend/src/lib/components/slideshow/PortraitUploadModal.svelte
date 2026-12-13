<script lang="ts">
  import { normalizePartialDate } from '../../dates';
  import { attachModalDialog } from '../../dialog';
  import { pb } from '../../pb';
  import { auth } from '../../state/auth.svelte';
  import type { DatePrecision, GraphPerson, TreeSummary } from '../../types';

  let {
    targetPerson = null,
    currentTreeId = '',
    onClose,
    onUploaded,
  }: {
    targetPerson?: GraphPerson | null;
    currentTreeId?: string;
    onClose: () => void;
    onUploaded: () => void;
  } = $props();

  const isPlaceholderUpload = $derived(Boolean(targetPerson && !targetPerson.claimed));

  let dialogEl = $state<HTMLDialogElement | undefined>(undefined);
  let selectedFile = $state<File | null>(null);
  let previewUrl = $state<string | null>(null);

  const now = new Date();
  let precision = $state<DatePrecision>('year');
  let year = $state(String(now.getFullYear()));
  let month = $state(String(now.getMonth() + 1));
  let day = $state(String(now.getDate()));
  let caption = $state('');

  let trees = $state<TreeSummary[]>([]);
  let selectedTreeIds = $state<string[]>([]);
  let loadingShares = $state(false);
  let uploading = $state(false);
  let errorMessage = $state('');

  $effect(() => {
    if (!dialogEl) return;
    return attachModalDialog(dialogEl, onClose);
  });

  $effect(() => {
    if (isPlaceholderUpload) return;

    let cancelled = false;
    loadingShares = true;
    pb.collection('trees')
      .getFullList<TreeSummary>({ sort: '-created' })
      .then((list) => {
        if (cancelled) return;
        trees = list;
        selectedTreeIds = list.map((t) => t.id);
        if (currentTreeId && !selectedTreeIds.includes(currentTreeId)) {
          selectedTreeIds = [...selectedTreeIds, currentTreeId];
        }
      })
      .catch(() => {
        // Non-fatal: user can still upload to their personal album even if tree list fails.
      })
      .finally(() => {
        if (!cancelled) loadingShares = false;
      });

    return () => {
      cancelled = true;
    };
  });

  $effect(() => {
    const url = previewUrl;
    return () => {
      if (url) URL.revokeObjectURL(url);
    };
  });

  function handleFileChange(event: Event) {
    const input = event.currentTarget as HTMLInputElement;
    const file = input.files?.[0] ?? null;
    selectedFile = file;
    previewUrl = file ? URL.createObjectURL(file) : null;
  }

  function toggleTreeShare(treeId: string) {
    if (selectedTreeIds.includes(treeId)) {
      selectedTreeIds = selectedTreeIds.filter((id) => id !== treeId);
    } else {
      selectedTreeIds = [...selectedTreeIds, treeId];
    }
  }

  async function handleSubmit(event: SubmitEvent) {
    event.preventDefault();
    if (!selectedFile) {
      errorMessage = 'Choose a photo to upload.';
      return;
    }

    let taken: { date: string; precision: DatePrecision } | null = null;
    try {
      taken = normalizePartialDate({ precision, year, month, day });
    } catch (err) {
      errorMessage = err instanceof Error ? err.message : 'Invalid date.';
      return;
    }
    if (!taken) {
      errorMessage = 'Enter the year this photo was taken.';
      return;
    }

    const userId = auth.user?.id;
    if (!userId) {
      errorMessage = 'You must be signed in to upload.';
      return;
    }

    uploading = true;
    errorMessage = '';

    try {
      const formData = new FormData();
      formData.append('image', selectedFile);
      formData.append('taken_at', taken.date);
      formData.append('date_precision', taken.precision);
      formData.append('caption', caption.trim());
      formData.append('uploaded_by', userId);

      if (isPlaceholderUpload && targetPerson) {
        formData.append('person', targetPerson.id);
        await pb.collection('portraits').create(formData);
      } else {
        const profile = await pb
          .collection('profiles')
          .getFirstListItem(pb.filter('owner_user = {:userId}', { userId }));
        formData.append('profile', profile.id);
        const created = await pb.collection('portraits').create(formData);

        await Promise.all(
          selectedTreeIds.map((treeId) =>
            pb.collection('portrait_shares').create({
              portrait: created.id,
              tree: treeId,
            }),
          ),
        );
      }

      dialogEl?.close();
      onUploaded();
    } catch (err) {
      errorMessage = err instanceof Error ? err.message : 'Could not upload portrait.';
    } finally {
      uploading = false;
    }
  }
</script>

<dialog
  bind:this={dialogEl}
  {...({ closedby: 'any' } as Record<string, unknown>)}
  aria-labelledby="upload-portrait-title"
  class="m-auto w-full max-w-md rounded-2xl border border-stone-200 bg-white p-6 shadow-xl"
>
  <div class="flex items-start justify-between gap-4">
    <div>
      <h1 id="upload-portrait-title" class="text-lg font-semibold text-stone-900">
        {#if isPlaceholderUpload && targetPerson}
          Add photo for {targetPerson.display_name}
        {:else}
          Add portrait to your album
        {/if}
      </h1>
      <p class="mt-0.5 text-xs text-stone-500">
        {#if isPlaceholderUpload}
          Stored on this placeholder node until they join and claim it.
        {:else}
          Uploaded once to your personal album and shared to the trees you select.
        {/if}
      </p>
    </div>
    <button
      type="button"
      onclick={() => dialogEl?.close()}
      aria-label="Close dialog"
      class="rounded-md px-2 py-0.5 text-lg leading-none text-stone-500 hover:bg-stone-100"
    >
      ×
    </button>
  </div>

  <form class="mt-5 space-y-4" onsubmit={handleSubmit}>
    <div>
      <label for="portrait-file" class="block text-sm font-medium text-stone-700">Photo</label>
      <div class="mt-1.5 flex items-center gap-4">
        <div
          class="flex h-20 w-20 shrink-0 items-center justify-center overflow-hidden rounded-full border border-stone-200 bg-stone-50"
        >
          {#if previewUrl}
            <img src={previewUrl} alt="Selected preview" class="h-full w-full object-cover" />
          {:else}
            <span class="text-xs text-stone-400">Preview</span>
          {/if}
        </div>
        <input
          id="portrait-file"
          type="file"
          required
          accept="image/jpeg,image/png,image/webp,image/gif"
          onchange={handleFileChange}
          class="block w-full text-xs text-stone-600 file:mr-3 file:rounded-lg file:border-0 file:bg-stone-100 file:px-3 file:py-2 file:text-xs file:font-medium file:text-stone-700 hover:file:bg-stone-200"
        />
      </div>
    </div>

    <div class="space-y-2">
      <div class="flex items-center justify-between">
        <label for="portrait-year" class="text-sm font-medium text-stone-700">When was this taken?</label>
        <select
          aria-label="Date precision"
          bind:value={precision}
          class="rounded-md border border-stone-300 bg-white px-2 py-1 text-xs text-stone-700"
        >
          <option value="year">Year only</option>
          <option value="month">Month & year</option>
          <option value="day">Exact day</option>
        </select>
      </div>

      <div class="grid grid-cols-3 gap-2">
        <!-- svelte-ignore a11y_autofocus -->
        <input
          id="portrait-year"
          type="text"
          required
          autofocus
          inputmode="numeric"
          maxlength={4}
          bind:value={year}
          placeholder="YYYY"
          class="rounded-lg border border-stone-300 px-3 py-2 text-sm focus:border-emerald-600 focus:outline-none focus:ring-2 focus:ring-emerald-600/20"
        />

        {#if precision === 'month' || precision === 'day'}
          <select
            aria-label="Month taken"
            bind:value={month}
            class="rounded-lg border border-stone-300 bg-white px-2 py-2 text-sm focus:border-emerald-600 focus:outline-none focus:ring-2 focus:ring-emerald-600/20"
          >
            <option value="1">Jan</option>
            <option value="2">Feb</option>
            <option value="3">Mar</option>
            <option value="4">Apr</option>
            <option value="5">May</option>
            <option value="6">Jun</option>
            <option value="7">Jul</option>
            <option value="8">Aug</option>
            <option value="9">Sep</option>
            <option value="10">Oct</option>
            <option value="11">Nov</option>
            <option value="12">Dec</option>
          </select>
        {/if}

        {#if precision === 'day'}
          <input
            aria-label="Day taken"
            type="text"
            required
            inputmode="numeric"
            maxlength={2}
            bind:value={day}
            placeholder="DD"
            class="rounded-lg border border-stone-300 px-3 py-2 text-sm focus:border-emerald-600 focus:outline-none focus:ring-2 focus:ring-emerald-600/20"
          />
        {/if}
      </div>
    </div>

    <div>
      <label for="portrait-caption" class="block text-sm font-medium text-stone-700">
        Caption <span class="font-normal text-stone-400">(optional)</span>
      </label>
      <input
        id="portrait-caption"
        type="text"
        maxlength={500}
        bind:value={caption}
        placeholder="e.g. Summer in Lisbon"
        class="mt-1 block w-full rounded-lg border border-stone-300 px-3 py-2 text-sm focus:border-emerald-600 focus:outline-none focus:ring-2 focus:ring-emerald-600/20"
      />
    </div>

    {#if !isPlaceholderUpload}
      <fieldset class="space-y-1.5">
        <legend class="text-sm font-medium text-stone-700">Share with trees</legend>
        {#if loadingShares}
          <p class="text-xs text-stone-400">Loading your trees...</p>
        {:else if trees.length === 0}
          <p class="text-xs text-stone-400">No trees yet—this will stay in your personal album.</p>
        {:else}
          <div class="max-h-32 space-y-1 overflow-auto rounded-lg border border-stone-200 p-2">
            {#each trees as tree (tree.id)}
              <label class="flex cursor-pointer items-center gap-2 rounded px-1.5 py-1 text-sm hover:bg-stone-50">
                <input
                  type="checkbox"
                  checked={selectedTreeIds.includes(tree.id)}
                  onchange={() => toggleTreeShare(tree.id)}
                  class="accent-emerald-700"
                />
                <span class="text-stone-800">{tree.name}</span>
              </label>
            {/each}
          </div>
        {/if}
      </fieldset>
    {/if}

    {#if errorMessage}
      <p role="alert" class="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">{errorMessage}</p>
    {/if}

    <div class="flex items-center justify-end gap-2 pt-2">
      <button
        type="button"
        onclick={() => dialogEl?.close()}
        class="rounded-lg border border-stone-300 px-4 py-2 text-sm font-medium text-stone-700 hover:bg-stone-100"
      >
        Cancel
      </button>
      <button
        type="submit"
        disabled={uploading}
        class="rounded-lg bg-emerald-700 px-4 py-2 text-sm font-medium text-white hover:bg-emerald-800 disabled:opacity-50"
      >
        {uploading ? 'Uploading...' : 'Upload Photo'}
      </button>
    </div>
  </form>
</dialog>
