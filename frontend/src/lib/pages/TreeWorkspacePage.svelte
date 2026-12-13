<script lang="ts">
  import TreeCanvas from '../components/tree/TreeCanvas.svelte';
  import { buildGenealogyLayout } from '../layout/genealogy';
  import { buildPortraitUrl, getFileToken, pb } from '../pb';
  import { router } from '../router.svelte';
  import type { GraphPerson, TreeGraphResponse } from '../types';

  let { treeId }: { treeId: string } = $props();

  let graph = $state<TreeGraphResponse | null>(null);
  let fileToken = $state('');
  let loading = $state(true);
  let errorMessage = $state('');
  let copiedInvite = $state(false);
  let selectedPerson = $state<GraphPerson | null>(null);

  async function loadGraph(id: string) {
    loading = true;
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
    } catch (err) {
      errorMessage = err instanceof Error ? err.message : 'Could not load family tree.';
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    void loadGraph(treeId);
  });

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
      <TreeCanvas nodes={layout.nodes} edges={layout.edges} />

      {#if selectedPerson}
        <aside class="absolute top-4 right-4 z-10 w-72 rounded-2xl border border-stone-200 bg-white p-4 shadow-md">
          <div class="flex items-start justify-between gap-2">
            <div>
              <h2 class="text-base font-semibold text-stone-900">{selectedPerson.display_name}</h2>
              <p class="text-xs text-stone-500">
                {selectedPerson.claimed ? 'Claimed member' : 'Unclaimed placeholder'}
              </p>
            </div>
            <button
              type="button"
              onclick={() => (selectedPerson = null)}
              aria-label="Close details"
              class="rounded-md px-2 py-0.5 text-sm text-stone-500 hover:bg-stone-100"
            >
              ×
            </button>
          </div>
          {#if selectedPerson.birth_date}
            <p class="mt-2 text-xs text-stone-600">Born: {selectedPerson.birth_date}</p>
          {/if}
          <p class="mt-3 text-xs text-stone-400">
            Portrait slideshow & editing arrive in Phase 3.
          </p>
        </aside>
      {/if}
    {/if}
  </div>
</div>
