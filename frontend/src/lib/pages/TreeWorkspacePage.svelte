<script lang="ts">
  import { untrack } from 'svelte';
  import FamilySlideshowModal from '../components/slideshow/FamilySlideshowModal.svelte';
  import NodeSlideshowModal from '../components/slideshow/NodeSlideshowModal.svelte';
  import PortraitUploadModal from '../components/slideshow/PortraitUploadModal.svelte';
  import AddRelativeModal from '../components/tree/AddRelativeModal.svelte';
  import TimeScrubber from '../components/tree/TimeScrubber.svelte';
  import TreeCanvas from '../components/tree/TreeCanvas.svelte';
  import { formatPartialDate } from '../dates';
  import { buildGenealogyLayout } from '../layout/genealogy';
  import { buildPortraitUrl, getFileToken, pb } from '../pb';
  import { router } from '../router.svelte';
  import { computeTreeYearBounds } from '../timeline';
  import type { GraphPerson, TreeGraphResponse } from '../types';

  let { treeId }: { treeId: string } = $props();

  let graph = $state<TreeGraphResponse | null>(null);
  let fileToken = $state('');
  let loading = $state(true);
  let errorMessage = $state('');
  let copiedInvite = $state(false);
  let refreshingToken = false;

  async function refreshFileToken() {
    if (refreshingToken) return;
    refreshingToken = true;
    try {
      fileToken = await getFileToken(true);
    } catch {
      // Ignore refresh errors; browser keeps fallback state.
    } finally {
      refreshingToken = false;
    }
  }

  let selectedPerson = $state<GraphPerson | null>(null);
  let addRelativeOpen = $state(false);
  let uploadTargetPerson = $state<GraphPerson | null>(null);
  let familySlideshowOpen = $state(false);

  let searchQuery = $state('');
  let focusNodeId = $state<string | null>(null);
  let focusTick = $state(0);

  const currentYear = new Date().getFullYear();
  let scrubberYear = $state(currentYear);

  const yearBounds = $derived(
    graph
      ? computeTreeYearBounds(graph.people, graph.portraits, currentYear)
      : { minYear: currentYear, maxYear: currentYear },
  );

  async function loadGraph(id: string, showSpinner = false) {
    if (showSpinner) {
      loading = true;
    }
    errorMessage = '';
    try {
      const [graphRes, token] = await Promise.all([
        pb.send<TreeGraphResponse>(`/api/family/trees/${encodeURIComponent(id)}/graph`, {
          method: 'GET',
        }),
        getFileToken(),
      ]);
      graph = graphRes;
      fileToken = token;
      if (selectedPerson) {
        selectedPerson = graphRes.people.find((p) => p.id === selectedPerson!.id) ?? null;
      }
    } catch (err) {
      errorMessage = err instanceof Error ? err.message : 'Could not load family tree.';
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    const id = treeId;
    selectedPerson = null;
    scrubberYear = currentYear;
    void untrack(() => loadGraph(id, true));
  });

  const searchMatches = $derived.by(() => {
    const q = searchQuery.trim().toLowerCase();
    if (!q || !graph) return [];
    return graph.people
      .filter((p) => p.display_name.toLowerCase().includes(q))
      .slice(0, 8);
  });

  function focusPerson(person: GraphPerson) {
    focusNodeId = person.id;
    focusTick += 1;
    selectedPerson = person;
    searchQuery = '';
  }

  const layout = $derived.by(() => {
    if (!graph) {
      return { nodes: [], edges: [] };
    }
    return buildGenealogyLayout(
      graph.people,
      graph.unions,
      graph.union_children,
      graph.portraits,
      {
        scrubberYear,
        resolvePortraitUrl: (pt) =>
          fileToken
            ? buildPortraitUrl(
                { id: pt.id, collectionId: pt.collection_id, collectionName: 'portraits' },
                pt.image,
                fileToken,
                '256x256t',
              )
            : '',
        onSelectPerson: (person) => {
          selectedPerson = person;
        },
        onAddPhoto: (person) => {
          uploadTargetPerson = person;
        },
        onImageError: () => {
          void refreshFileToken();
        },
      },
    );
  });

  async function copyInviteLink() {
    if (!graph) return;
    const url = `${window.location.origin}/join/${encodeURIComponent(graph.tree.invite_code)}`;
    await navigator.clipboard.writeText(url);
    copiedInvite = true;
    setTimeout(() => {
      copiedInvite = false;
    }, 2000);
  }

  async function handleRelativeCreated(newPersonId: string) {
    addRelativeOpen = false;
    await loadGraph(treeId);
    focusNodeId = newPersonId;
    focusTick += 1;
  }

  async function handlePortraitUploaded() {
    uploadTargetPerson = null;
    await loadGraph(treeId);
  }
</script>

<div class="flex h-[calc(100vh-53px)] flex-col">
  <div class="flex flex-wrap items-center justify-between gap-3 border-b border-stone-200 bg-white px-6 py-3">
    <div class="flex items-center gap-3">
      <button
        type="button"
        onclick={() => router.navigate('/')}
        class="rounded-md border border-stone-200 px-2.5 py-1 text-xs font-medium text-stone-600 hover:bg-stone-100"
      >
        ← My Trees
      </button>
      {#if graph}
        <div>
          <h1 class="text-base font-semibold text-stone-900">{graph.tree.name}</h1>
          <p class="text-xs text-stone-500">
            {graph.people.length} {graph.people.length === 1 ? 'person' : 'people'}
          </p>
        </div>
      {/if}
    </div>

    {#if graph}
      <div class="flex items-center gap-2">
        <div class="relative">
          <label for="tree-search" class="sr-only">Search people in this tree</label>
          <input
            id="tree-search"
            type="search"
            bind:value={searchQuery}
            placeholder="Find a relative..."
            class="w-44 rounded-lg border border-stone-300 px-3 py-1.5 text-xs focus:border-emerald-600 focus:outline-none focus:ring-2 focus:ring-emerald-600/20 sm:w-56"
          />
          {#if searchMatches.length > 0}
            <ul
              class="absolute right-0 left-0 z-20 mt-1 max-h-60 overflow-auto rounded-xl border border-stone-200 bg-white py-1 shadow-lg"
            >
              {#each searchMatches as person (person.id)}
                <li>
                  <button
                    type="button"
                    onclick={() => focusPerson(person)}
                    class="flex w-full items-center justify-between px-3 py-2 text-left text-xs hover:bg-stone-100"
                  >
                    <span class="font-medium text-stone-900">{person.display_name}</span>
                    {#if person.birth_date}
                      <span class="text-stone-400">
                        {formatPartialDate(person.birth_date, person.birth_precision)}
                      </span>
                    {/if}
                  </button>
                </li>
              {/each}
            </ul>
          {/if}
        </div>

        <button
          type="button"
          disabled={graph.portraits.length === 0}
          onclick={() => (familySlideshowOpen = true)}
          class="rounded-lg border border-stone-300 bg-white px-3 py-1.5 text-xs font-medium text-stone-700 hover:bg-stone-100 disabled:opacity-40"
        >
          Family Slideshow ({graph.portraits.length})
        </button>

        <button
          type="button"
          onclick={() => (addRelativeOpen = true)}
          class="rounded-lg bg-emerald-700 px-3 py-1.5 text-xs font-medium text-white hover:bg-emerald-800"
        >
          + Add Relative
        </button>

        <button
          type="button"
          onclick={copyInviteLink}
          class="rounded-lg border border-stone-300 bg-white px-3 py-1.5 text-xs font-medium text-stone-700 hover:bg-stone-100"
        >
          {copiedInvite ? 'Invite Copied!' : 'Copy Invite Link'}
        </button>
      </div>
    {/if}
  </div>

  <div class="relative flex-1 bg-stone-50">
    {#if loading}
      <div class="flex h-full items-center justify-center">
        <p class="text-sm text-stone-500">Loading family tree...</p>
      </div>
    {:else if errorMessage || !graph}
      <div class="flex h-full flex-col items-center justify-center gap-3 px-6 text-center">
        <p role="alert" class="text-sm text-red-700">{errorMessage || 'Tree not found.'}</p>
        <button
          type="button"
          onclick={() => router.navigate('/')}
          class="rounded-lg bg-stone-900 px-4 py-2 text-sm font-medium text-white hover:bg-stone-800"
        >
          Back to My Trees
        </button>
      </div>
    {:else}
      <TreeCanvas nodes={layout.nodes} edges={layout.edges} {focusNodeId} {focusTick} />
    {/if}
  </div>

  {#if graph}
    <TimeScrubber minYear={yearBounds.minYear} maxYear={yearBounds.maxYear} bind:year={scrubberYear} />
  {/if}
</div>

{#if selectedPerson && graph && !addRelativeOpen && !uploadTargetPerson && !familySlideshowOpen}
  <NodeSlideshowModal
    person={selectedPerson}
    people={graph.people}
    unions={graph.unions}
    unionChildren={graph.union_children}
    portraits={graph.portraits}
    {fileToken}
    onClose={() => (selectedPerson = null)}
    onAddPhoto={(p) => {
      uploadTargetPerson = p;
    }}
    onAddRelative={() => {
      addRelativeOpen = true;
    }}
    onSelectPerson={(p) => focusPerson(p)}
    onUpdated={() => loadGraph(treeId)}
  />
{/if}

{#if addRelativeOpen && graph}
  <AddRelativeModal
    treeId={graph.tree.id}
    people={graph.people}
    initialAnchorId={selectedPerson?.id}
    unions={graph.unions}
    unionChildren={graph.union_children}
    onClose={() => (addRelativeOpen = false)}
    onCreated={handleRelativeCreated}
  />
{/if}

{#if uploadTargetPerson && graph}
  <PortraitUploadModal
    targetPerson={uploadTargetPerson}
    currentTreeId={graph.tree.id}
    onClose={() => (uploadTargetPerson = null)}
    onUploaded={handlePortraitUploaded}
  />
{/if}

{#if familySlideshowOpen && graph}
  <FamilySlideshowModal
    treeName={graph.tree.name}
    people={graph.people}
    portraits={graph.portraits}
    {fileToken}
    onClose={() => (familySlideshowOpen = false)}
  />
{/if}
