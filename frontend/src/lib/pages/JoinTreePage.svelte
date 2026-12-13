<script lang="ts">
  import { pb } from '../pb';
  import { router } from '../router.svelte';
  import type { InvitePreviewResponse, JoinRelationship, JoinTreeResponse } from '../types';

  let { code }: { code: string } = $props();

  let invite = $state<InvitePreviewResponse | null>(null);
  let loading = $state(true);
  let loadError = $state('');

  let joinMode = $state<'claim' | 'link'>('claim');
  let selectedPlaceholderId = $state('');
  let linkTargetId = $state('');
  let relationship = $state<JoinRelationship>('child');

  let joining = $state(false);
  let joinError = $state('');

  async function loadInvite(inviteCode: string) {
    loading = true;
    loadError = '';
    try {
      const res = await pb.send<InvitePreviewResponse>(
        `/api/family/invites/${encodeURIComponent(inviteCode)}`,
        { method: 'GET' },
      );
      invite = res;

      if (res.unclaimed_placeholders.length > 0) {
        joinMode = 'claim';
        selectedPlaceholderId = res.unclaimed_placeholders[0].id;
      } else {
        joinMode = 'link';
      }

      if (res.existing_people.length > 0) {
        linkTargetId = res.existing_people[0].id;
      }
    } catch (err) {
      loadError = err instanceof Error ? err.message : 'Invite link is invalid or expired.';
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    void loadInvite(code);
  });

  async function handleJoin(event: SubmitEvent) {
    event.preventDefault();
    if (!invite) return;

    joining = true;
    joinError = '';
    try {
      const body =
        joinMode === 'claim'
          ? { claim_person_id: selectedPlaceholderId }
          : { link_to_person_id: linkTargetId, relationship };

      const res = await pb.send<JoinTreeResponse>(
        `/api/family/invites/${encodeURIComponent(code)}/join`,
        { method: 'POST', body },
      );
      router.navigate(`/tree/${res.tree_id}`, true);
    } catch (err) {
      joinError = err instanceof Error ? err.message : 'Could not join this tree.';
    } finally {
      joining = false;
    }
  }
</script>

<main class="mx-auto max-w-xl px-6 py-12">
  {#if loading}
    <p class="text-sm text-stone-500">Loading invite...</p>
  {:else if loadError || !invite}
    <div class="rounded-2xl border border-red-200 bg-white p-6">
      <h1 class="text-lg font-semibold text-stone-900">Invite not found</h1>
      <p class="mt-1 text-sm text-red-700">{loadError || 'Invalid invite code.'}</p>
      <button
        type="button"
        onclick={() => router.navigate('/')}
        class="mt-4 rounded-lg bg-stone-900 px-4 py-2 text-sm font-medium text-white hover:bg-stone-800"
      >
        Back to My Trees
      </button>
    </div>
  {:else if invite.already_member}
    <div class="rounded-2xl border border-stone-200 bg-white p-8 shadow-xs">
      <h1 class="text-xl font-semibold text-stone-900">You're already in {invite.tree.name}</h1>
      <p class="mt-1 text-sm text-stone-600">Jump straight into the tree workspace.</p>
      <button
        type="button"
        onclick={() => router.navigate(`/tree/${invite!.tree.id}`, true)}
        class="mt-5 rounded-lg bg-emerald-700 px-4 py-2 text-sm font-medium text-white hover:bg-emerald-800"
      >
        Open {invite.tree.name}
      </button>
    </div>
  {:else}
    <div class="rounded-2xl border border-stone-200 bg-white p-8 shadow-xs">
      <p class="text-xs font-semibold uppercase tracking-wide text-emerald-700">Family Tree Invite</p>
      <h1 class="mt-1 text-2xl font-semibold text-stone-900">Join {invite.tree.name}</h1>
      <p class="mt-1 text-sm text-stone-600">
        Claim your existing spot on the tree or connect yourself to a relative already on it.
      </p>

      {#if invite.unclaimed_placeholders.length > 0}
        <div class="mt-6 grid grid-cols-2 rounded-lg bg-stone-100 p-1 text-sm font-medium">
          <button
            type="button"
            class="rounded-md py-1.5 transition {joinMode === 'claim'
              ? 'bg-white text-stone-900 shadow-xs'
              : 'text-stone-600 hover:text-stone-900'}"
            onclick={() => (joinMode = 'claim')}
          >
            That's me
          </button>
          <button
            type="button"
            class="rounded-md py-1.5 transition {joinMode === 'link'
              ? 'bg-white text-stone-900 shadow-xs'
              : 'text-stone-600 hover:text-stone-900'}"
            onclick={() => (joinMode = 'link')}
          >
            I'm not on it yet
          </button>
        </div>
      {/if}

      <form class="mt-6 space-y-4" onsubmit={handleJoin}>
        {#if joinMode === 'claim' && invite.unclaimed_placeholders.length > 0}
          <fieldset class="space-y-2">
            <legend class="text-sm font-medium text-stone-700">Select your placeholder node</legend>
            {#each invite.unclaimed_placeholders as person (person.id)}
              <label
                class="flex cursor-pointer items-center justify-between rounded-xl border p-3 transition {selectedPlaceholderId === person.id
                  ? 'border-emerald-600 bg-emerald-50/50'
                  : 'border-stone-200 hover:bg-stone-50'}"
              >
                <span class="flex items-center gap-3">
                  <input
                    type="radio"
                    name="placeholder"
                    value={person.id}
                    bind:group={selectedPlaceholderId}
                    class="accent-emerald-700"
                  />
                  <span class="text-sm font-medium text-stone-900">
                    {person.display_name || 'Unnamed relative'}
                  </span>
                </span>
                {#if person.birth_date}
                  <span class="text-xs text-stone-500">b. {person.birth_date.slice(0, 4)}</span>
                {/if}
              </label>
            {/each}
          </fieldset>
        {:else}
          <div>
            <label for="link-relationship" class="block text-sm font-medium text-stone-700">
              I am the...
            </label>
            <select
              id="link-relationship"
              bind:value={relationship}
              class="mt-1 block w-full rounded-lg border border-stone-300 bg-white px-3 py-2 text-sm focus:border-emerald-600 focus:outline-none focus:ring-2 focus:ring-emerald-600/20"
            >
              <option value="child">Child of</option>
              <option value="partner">Partner / Spouse of</option>
              <option value="parent">Parent of</option>
            </select>
          </div>

          <div>
            <label for="link-target" class="block text-sm font-medium text-stone-700">
              Relative on the tree
            </label>
            <select
              id="link-target"
              required
              bind:value={linkTargetId}
              class="mt-1 block w-full rounded-lg border border-stone-300 bg-white px-3 py-2 text-sm focus:border-emerald-600 focus:outline-none focus:ring-2 focus:ring-emerald-600/20"
            >
              {#each invite.existing_people as person (person.id)}
                <option value={person.id}>
                  {person.display_name || 'Unnamed relative'}
                </option>
              {/each}
            </select>
          </div>
        {/if}

        {#if joinError}
          <p role="alert" class="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">{joinError}</p>
        {/if}

        <div class="flex items-center gap-3 pt-2">
          <button
            type="submit"
            disabled={joining}
            class="flex-1 rounded-lg bg-emerald-700 px-4 py-2.5 text-sm font-medium text-white hover:bg-emerald-800 disabled:opacity-50"
          >
            {joining ? 'Joining...' : `Join ${invite.tree.name}`}
          </button>
          <button
            type="button"
            onclick={() => router.navigate('/')}
            class="rounded-lg border border-stone-300 px-4 py-2.5 text-sm font-medium text-stone-700 hover:bg-stone-100"
          >
            Cancel
          </button>
        </div>
      </form>
    </div>
  {/if}
</main>
