<script lang="ts">
  import { pb } from '../pb';
  import { router } from '../router.svelte';
  import type { CreateTreeResponse, TreeSummary } from '../types';

  let trees = $state<TreeSummary[]>([]);
  let loading = $state(true);
  let loadError = $state('');

  let newTreeName = $state('');
  let creating = $state(false);
  let createError = $state('');

  let inviteInput = $state('');
  let copiedTreeId = $state<string | null>(null);

  async function loadTrees() {
    loading = true;
    loadError = '';
    try {
      const records = await pb.collection('trees').getFullList<TreeSummary>({ sort: '-created' });
      trees = records;
    } catch (err) {
      loadError = err instanceof Error ? err.message : 'Could not load your trees.';
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    void loadTrees();
  });

  async function handleCreateTree(event: SubmitEvent) {
    event.preventDefault();
    const name = newTreeName.trim();
    if (!name) return;

    creating = true;
    createError = '';
    try {
      const res = await pb.send<CreateTreeResponse>('/api/family/trees', {
        method: 'POST',
        body: { name },
      });
      trees = [res.tree, ...trees];
      newTreeName = '';
      router.navigate(`/tree/${res.tree.id}`);
    } catch (err) {
      createError = err instanceof Error ? err.message : 'Could not create tree.';
    } finally {
      creating = false;
    }
  }

  function handleJoinSubmit(event: SubmitEvent) {
    event.preventDefault();
    const raw = inviteInput.trim();
    if (!raw) return;

    // Accept either a raw invite code or a full /join/{code} URL.
    const match = raw.match(/\/join\/([^/?#]+)/);
    const code = match ? match[1] : raw;
    router.navigate(`/join/${encodeURIComponent(code)}`);
  }

  async function copyInviteLink(tree: TreeSummary) {
    const url = `${window.location.origin}/join/${encodeURIComponent(tree.invite_code)}`;
    await navigator.clipboard.writeText(url);
    copiedTreeId = tree.id;
    setTimeout(() => {
      if (copiedTreeId === tree.id) {
        copiedTreeId = null;
      }
    }, 2000);
  }
</script>

<main class="mx-auto max-w-4xl px-6 py-10">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight text-stone-900">My Family Trees</h1>
      <p class="mt-1 text-sm text-stone-600">
        Open a tree, start a new one, or join a relative's tree with an invite link.
      </p>
    </div>
    <button
      type="button"
      onclick={() => router.navigate('/album')}
      class="rounded-lg border border-stone-300 bg-white px-4 py-2 text-sm font-medium text-stone-700 hover:bg-stone-100"
    >
      My Album
    </button>
  </div>

  <section class="mt-8 grid gap-6 md:grid-cols-2">
    <form
      onsubmit={handleCreateTree}
      class="rounded-2xl border border-stone-200 bg-white p-6 shadow-xs"
    >
      <h2 class="text-base font-semibold text-stone-900">Create a new tree</h2>
      <p class="mt-1 text-sm text-stone-600">Start a fresh family graph and get a shareable invite link.</p>
      <div class="mt-4 flex gap-2">
        <label for="new-tree-name" class="sr-only">Tree name</label>
        <input
          id="new-tree-name"
          type="text"
          required
          bind:value={newTreeName}
          placeholder="e.g. Maternal Side"
          class="min-w-0 flex-1 rounded-lg border border-stone-300 px-3 py-2 text-sm focus:border-emerald-600 focus:outline-none focus:ring-2 focus:ring-emerald-600/20"
        />
        <button
          type="submit"
          disabled={creating}
          class="rounded-lg bg-emerald-700 px-4 py-2 text-sm font-medium text-white hover:bg-emerald-800 disabled:opacity-50"
        >
          {creating ? 'Creating...' : 'Create'}
        </button>
      </div>
      {#if createError}
        <p role="alert" class="mt-2 text-sm text-red-700">{createError}</p>
      {/if}
    </form>

    <form
      onsubmit={handleJoinSubmit}
      class="rounded-2xl border border-stone-200 bg-white p-6 shadow-xs"
    >
      <h2 class="text-base font-semibold text-stone-900">Join with an invite</h2>
      <p class="mt-1 text-sm text-stone-600">Paste an invite code or link shared by a family member.</p>
      <div class="mt-4 flex gap-2">
        <label for="invite-code-input" class="sr-only">Invite code or URL</label>
        <input
          id="invite-code-input"
          type="text"
          required
          bind:value={inviteInput}
          placeholder="Invite code or link"
          class="min-w-0 flex-1 rounded-lg border border-stone-300 px-3 py-2 text-sm focus:border-emerald-600 focus:outline-none focus:ring-2 focus:ring-emerald-600/20"
        />
        <button
          type="submit"
          class="rounded-lg border border-stone-300 bg-stone-900 px-4 py-2 text-sm font-medium text-white hover:bg-stone-800"
        >
          Continue
        </button>
      </div>
    </form>
  </section>

  <section class="mt-10">
    <h2 class="text-sm font-semibold uppercase tracking-wide text-stone-500">Your Trees</h2>

    {#if loading}
      <p class="mt-4 text-sm text-stone-500">Loading your trees...</p>
    {:else if loadError}
      <p role="alert" class="mt-4 rounded-lg bg-red-50 px-4 py-3 text-sm text-red-700">{loadError}</p>
    {:else if trees.length === 0}
      <div class="mt-4 rounded-2xl border border-dashed border-stone-300 bg-white p-8 text-center">
        <p class="text-sm text-stone-600">You aren't part of any family trees yet. Create one above or paste an invite code.</p>
      </div>
    {:else}
      <ul class="mt-4 grid gap-4 sm:grid-cols-2">
        {#each trees as tree (tree.id)}
          <li class="flex flex-col justify-between rounded-2xl border border-stone-200 bg-white p-5 shadow-xs">
            <div>
              <h3 class="text-lg font-semibold text-stone-900">{tree.name}</h3>
              <p class="mt-1 font-mono text-xs text-stone-500">Invite: {tree.invite_code}</p>
            </div>
            <div class="mt-5 flex items-center gap-2">
              <button
                type="button"
                onclick={() => router.navigate(`/tree/${tree.id}`)}
                class="flex-1 rounded-lg bg-emerald-700 px-3 py-2 text-sm font-medium text-white hover:bg-emerald-800"
              >
                Open Tree
              </button>
              <button
                type="button"
                onclick={() => copyInviteLink(tree)}
                class="rounded-lg border border-stone-300 px-3 py-2 text-sm font-medium text-stone-700 hover:bg-stone-100"
              >
                {copiedTreeId === tree.id ? 'Copied!' : 'Copy Invite'}
              </button>
            </div>
          </li>
        {/each}
      </ul>
    {/if}
  </section>
</main>
