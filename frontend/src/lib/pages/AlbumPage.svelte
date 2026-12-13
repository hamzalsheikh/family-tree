<script lang="ts">
  import { untrack } from 'svelte';
  import { indexSharesByPortrait, type PortraitShareRecord } from '../album';
  import PortraitUploadModal from '../components/slideshow/PortraitUploadModal.svelte';
  import { formatPartialDate } from '../dates';
  import { buildPortraitUrl, getFileToken, pb } from '../pb';
  import { auth } from '../state/auth.svelte';
  import type { DatePrecision, TreeSummary } from '../types';

  interface AlbumPortrait {
    id: string;
    collectionId: string;
    collectionName: string;
    image: string;
    taken_at: string;
    date_precision: DatePrecision;
    caption?: string;
    created: string;
  }

  let portraits = $state<AlbumPortrait[]>([]);
  let trees = $state<TreeSummary[]>([]);
  let sharesByPortrait = $state<Map<string, Map<string, string>>>(new Map());
  let fileToken = $state('');

  let loading = $state(true);
  let errorMessage = $state('');
  let uploadOpen = $state(false);
  let pendingDeleteId = $state<string | null>(null);
  let busyKey = $state<string | null>(null);

  async function loadAlbum(showSpinner = false) {
    const userId = auth.user?.id;
    if (!userId) return;

    if (showSpinner) {
      loading = true;
    }
    errorMessage = '';

    try {
      const [profile, treeList, token] = await Promise.all([
        pb.collection('profiles').getFirstListItem(pb.filter('owner_user = {:userId}', { userId })),
        pb.collection('trees').getFullList<TreeSummary>({ sort: '-created' }),
        getFileToken(),
      ]);

      const [portraitList, shareList] = await Promise.all([
        pb.collection('portraits').getFullList<AlbumPortrait>({
          filter: pb.filter('profile = {:profileId}', { profileId: profile.id }),
          sort: '-taken_at,-created',
        }),
        pb.collection('portrait_shares').getFullList<PortraitShareRecord>({
          filter: pb.filter('portrait.profile = {:profileId}', { profileId: profile.id }),
        }),
      ]);

      portraits = portraitList;
      trees = treeList;
      sharesByPortrait = indexSharesByPortrait(shareList);
      fileToken = token;
    } catch (err) {
      errorMessage = err instanceof Error ? err.message : 'Could not load your album.';
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    const userId = auth.user?.id;
    if (!userId) return;
    void untrack(() => loadAlbum(true));
  });

  async function toggleShare(portraitId: string, treeId: string) {
    const key = `${portraitId}:${treeId}`;
    busyKey = key;
    errorMessage = '';

    try {
      const existingShareId = sharesByPortrait.get(portraitId)?.get(treeId);
      if (existingShareId) {
        await pb.collection('portrait_shares').delete(existingShareId);
      } else {
        await pb.collection('portrait_shares').create({
          portrait: portraitId,
          tree: treeId,
        });
      }
      await loadAlbum();
    } catch (err) {
      errorMessage = err instanceof Error ? err.message : 'Could not update tree share.';
    } finally {
      busyKey = null;
    }
  }

  async function deletePortrait(portraitId: string) {
    busyKey = portraitId;
    errorMessage = '';
    try {
      await pb.collection('portraits').delete(portraitId);
      pendingDeleteId = null;
      await loadAlbum();
    } catch (err) {
      errorMessage = err instanceof Error ? err.message : 'Could not delete portrait.';
    } finally {
      busyKey = null;
    }
  }
</script>

<main class="mx-auto max-w-5xl px-6 py-10">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight text-stone-900">My Portrait Album</h1>
      <p class="mt-1 text-sm text-stone-600">
        Upload photos once and choose which family trees can see each portrait.
      </p>
    </div>

    <button
      type="button"
      onclick={() => (uploadOpen = true)}
      class="rounded-lg bg-emerald-700 px-4 py-2 text-sm font-medium text-white hover:bg-emerald-800"
    >
      + Add Portrait
    </button>
  </div>

  {#if errorMessage}
    <p role="alert" class="mt-6 rounded-lg bg-red-50 px-4 py-3 text-sm text-red-700">
      {errorMessage}
    </p>
  {/if}

  {#if loading}
    <p class="mt-8 text-sm text-stone-500">Loading your portraits...</p>
  {:else if portraits.length === 0}
    <div class="mt-8 rounded-2xl border border-dashed border-stone-300 bg-white p-10 text-center">
      <p class="text-sm text-stone-600">
        Your personal album is empty. Add your first portrait to share it across your family trees.
      </p>
      <button
        type="button"
        onclick={() => (uploadOpen = true)}
        class="mt-4 rounded-lg bg-emerald-700 px-4 py-2 text-sm font-medium text-white hover:bg-emerald-800"
      >
        + Add First Portrait
      </button>
    </div>
  {:else}
    <ul class="mt-8 grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
      {#each portraits as pt (pt.id)}
        {@const thumbUrl = fileToken ? buildPortraitUrl(pt, pt.image, fileToken, '256x256t') : ''}
        {@const sharedTrees = sharesByPortrait.get(pt.id)}
        <li class="flex flex-col overflow-hidden rounded-2xl border border-stone-200 bg-white shadow-xs">
          <div class="aspect-square w-full bg-stone-100">
            {#if thumbUrl}
              <img
                src={thumbUrl}
                alt={pt.caption || formatPartialDate(pt.taken_at, pt.date_precision)}
                class="h-full w-full object-cover"
              />
            {/if}
          </div>

          <div class="flex flex-1 flex-col justify-between p-4">
            <div>
              <p class="text-sm font-semibold text-stone-900">
                {formatPartialDate(pt.taken_at, pt.date_precision)}
              </p>
              {#if pt.caption}
                <p class="mt-0.5 text-xs text-stone-600">{pt.caption}</p>
              {/if}

              {#if trees.length > 0}
                <fieldset class="mt-3 border-t border-stone-100 pt-3">
                  <legend class="text-[11px] font-semibold uppercase tracking-wide text-stone-400">
                    Shared to trees
                  </legend>
                  <div class="mt-1.5 space-y-1">
                    {#each trees as tree (tree.id)}
                      {@const isShared = Boolean(sharedTrees?.has(tree.id))}
                      {@const toggling = busyKey === `${pt.id}:${tree.id}`}
                      <label class="flex cursor-pointer items-center gap-2 text-xs text-stone-700">
                        <input
                          type="checkbox"
                          checked={isShared}
                          disabled={toggling}
                          onchange={() => toggleShare(pt.id, tree.id)}
                          class="accent-emerald-700"
                        />
                        <span class="truncate">{tree.name}</span>
                      </label>
                    {/each}
                  </div>
                </fieldset>
              {/if}
            </div>

            <div class="mt-4 flex items-center justify-end border-t border-stone-100 pt-3">
              {#if pendingDeleteId === pt.id}
                <div class="flex items-center gap-2">
                  <button
                    type="button"
                    onclick={() => (pendingDeleteId = null)}
                    class="text-xs text-stone-500 hover:text-stone-800"
                  >
                    Cancel
                  </button>
                  <button
                    type="button"
                    disabled={busyKey === pt.id}
                    onclick={() => deletePortrait(pt.id)}
                    class="rounded bg-red-600 px-2.5 py-1 text-xs font-medium text-white hover:bg-red-700 disabled:opacity-50"
                  >
                    Confirm delete
                  </button>
                </div>
              {:else}
                <button
                  type="button"
                  onclick={() => (pendingDeleteId = pt.id)}
                  class="text-xs font-medium text-stone-400 hover:text-red-600"
                >
                  Delete
                </button>
              {/if}
            </div>
          </div>
        </li>
      {/each}
    </ul>
  {/if}
</main>

{#if uploadOpen}
  <PortraitUploadModal
    onClose={() => (uploadOpen = false)}
    onUploaded={() => {
      uploadOpen = false;
      void loadAlbum();
    }}
  />
{/if}
