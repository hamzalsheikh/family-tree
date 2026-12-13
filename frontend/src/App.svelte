<script lang="ts">
  import AuthPage from './lib/pages/AuthPage.svelte';
  import JoinTreePage from './lib/pages/JoinTreePage.svelte';
  import TreesHubPage from './lib/pages/TreesHubPage.svelte';
  import { router } from './lib/router.svelte';
  import { auth } from './lib/state/auth.svelte';
</script>

{#if !auth.isAuthenticated}
  <AuthPage pendingInviteCode={router.current.name === 'join' ? router.current.code : ''} />
{:else}
  <div class="min-h-screen bg-stone-50">
    <header class="border-b border-stone-200 bg-white">
      <div class="mx-auto flex max-w-6xl items-center justify-between px-6 py-3">
        <button
          type="button"
          onclick={() => router.navigate('/')}
          class="text-lg font-semibold tracking-tight text-stone-900 hover:text-emerald-700"
        >
          FamilyTree
        </button>

        <nav class="flex items-center gap-4 text-sm">
          <button
            type="button"
            onclick={() => router.navigate('/')}
            class="font-medium {router.current.name === 'hub'
              ? 'text-emerald-700'
              : 'text-stone-600 hover:text-stone-900'}"
          >
            My Trees
          </button>
          <button
            type="button"
            onclick={() => router.navigate('/album')}
            class="font-medium {router.current.name === 'album'
              ? 'text-emerald-700'
              : 'text-stone-600 hover:text-stone-900'}"
          >
            My Album
          </button>
          <span class="hidden text-stone-400 sm:inline">|</span>
          <span class="hidden text-stone-600 sm:inline">
            {auth.user?.display_name || auth.user?.email}
          </span>
          <button
            type="button"
            onclick={() => auth.logout()}
            class="rounded-md border border-stone-300 px-2.5 py-1 text-xs font-medium text-stone-700 hover:bg-stone-100"
          >
            Sign out
          </button>
        </nav>
      </div>
    </header>

    {#if router.current.name === 'hub'}
      <TreesHubPage />
    {:else if router.current.name === 'join'}
      <JoinTreePage code={router.current.code} />
    {:else if router.current.name === 'tree'}
      <main class="mx-auto max-w-4xl px-6 py-12">
        <div class="rounded-2xl border border-stone-200 bg-white p-8">
          <h1 class="text-xl font-semibold text-stone-900">Tree Workspace</h1>
          <p class="mt-2 text-sm text-stone-600">
            Tree <code class="rounded bg-stone-100 px-1.5 py-0.5">{router.current.treeId}</code> —
            interactive graph canvas comes in Phase 2.
          </p>
          <button
            type="button"
            onclick={() => router.navigate('/')}
            class="mt-4 rounded-lg border border-stone-300 px-3 py-1.5 text-sm font-medium text-stone-700 hover:bg-stone-100"
          >
            Back to My Trees
          </button>
        </div>
      </main>
    {:else if router.current.name === 'album'}
      <main class="mx-auto max-w-4xl px-6 py-12">
        <div class="rounded-2xl border border-stone-200 bg-white p-8">
          <h1 class="text-xl font-semibold text-stone-900">My Portrait Album</h1>
          <p class="mt-2 text-sm text-stone-600">
            Personal portrait uploads and per-tree sharing come in Phase 3.
          </p>
          <button
            type="button"
            onclick={() => router.navigate('/')}
            class="mt-4 rounded-lg border border-stone-300 px-3 py-1.5 text-sm font-medium text-stone-700 hover:bg-stone-100"
          >
            Back to My Trees
          </button>
        </div>
      </main>
    {/if}
  </div>
{/if}
