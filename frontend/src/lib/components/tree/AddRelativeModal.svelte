<script lang="ts">
  import { normalizePartialDate } from '../../dates';
  import { attachModalDialog } from '../../dialog';
  import { pb } from '../../pb';
  import { auth } from '../../state/auth.svelte';
  import type {
    DatePrecision,
    GraphPerson,
    GraphUnion,
    GraphUnionChild,
    JoinRelationship,
  } from '../../types';

  let {
    treeId,
    people,
    initialAnchorId = '',
    unions,
    unionChildren,
    onClose,
    onCreated,
  }: {
    treeId: string;
    people: GraphPerson[];
    initialAnchorId?: string;
    unions: GraphUnion[];
    unionChildren: GraphUnionChild[];
    onClose: () => void;
    onCreated: (newPersonId: string) => void;
  } = $props();

  let dialogEl = $state<HTMLDialogElement | undefined>(undefined);
  let anchorPersonId = $state('');

  $effect(() => {
    if (!anchorPersonId) {
      anchorPersonId =
        initialAnchorId || people.find((p) => p.owned_by_me)?.id || people[0]?.id || '';
    }
  });
  let relationship = $state<JoinRelationship>('child');
  let displayName = $state('');
  let birthPrecision = $state<DatePrecision>('year');
  let birthYear = $state('');
  let birthMonth = $state('1');
  let birthDay = $state('');
  let saving = $state(false);
  let errorMessage = $state('');

  $effect(() => {
    if (!dialogEl) return;
    return attachModalDialog(dialogEl, onClose);
  });

  async function handleSubmit(event: SubmitEvent) {
    event.preventDefault();
    const name = displayName.trim();
    if (!name) return;

    errorMessage = '';
    let birth: { date: string; precision: DatePrecision } | null = null;
    try {
      birth = normalizePartialDate({
        precision: birthPrecision,
        year: birthYear,
        month: birthMonth,
        day: birthDay,
      });
    } catch (err) {
      errorMessage = err instanceof Error ? err.message : 'Invalid birth date.';
      return;
    }

    saving = true;
    try {
      const newPerson = await pb.collection('people').create({
        tree: treeId,
        display_name: name,
        birth_date: birth?.date ?? '',
        birth_precision: birth?.precision ?? '',
        created_by: auth.user?.id ?? '',
      });

      if (relationship === 'partner') {
        await pb.collection('unions').create({
          tree: treeId,
          partner1: anchorPersonId,
          partner2: newPerson.id,
        });
      } else if (relationship === 'child') {
        const existingUnion = unions.find(
          (u) => u.partner1 === anchorPersonId || u.partner2 === anchorPersonId,
        );
        const unionId = existingUnion
          ? existingUnion.id
          : (
              await pb.collection('unions').create({
                tree: treeId,
                partner1: anchorPersonId,
              })
            ).id;

        await pb.collection('union_children').create({
          tree: treeId,
          union: unionId,
          child: newPerson.id,
        });
      } else if (relationship === 'parent') {
        // Fill partner2 on an existing single-parent union if one exists for anchorPersonId.
        const parentLink = unionChildren.find((uc) => uc.child === anchorPersonId);
        const existingParentUnion = parentLink
          ? unions.find((u) => u.id === parentLink.union)
          : undefined;

        if (existingParentUnion && !existingParentUnion.partner2) {
          await pb.collection('unions').update(existingParentUnion.id, {
            partner2: newPerson.id,
          });
        } else {
          const parentUnion = await pb.collection('unions').create({
            tree: treeId,
            partner1: newPerson.id,
          });
          await pb.collection('union_children').create({
            tree: treeId,
            union: parentUnion.id,
            child: anchorPersonId,
          });
        }
      }

      dialogEl?.close();
      onCreated(newPerson.id);
    } catch (err) {
      errorMessage = err instanceof Error ? err.message : 'Could not add relative.';
    } finally {
      saving = false;
    }
  }
</script>

<dialog
  bind:this={dialogEl}
  {...({ closedby: 'any' } as Record<string, unknown>)}
  aria-labelledby="add-relative-title"
  class="m-auto w-full max-w-md rounded-2xl border border-stone-200 bg-white p-6 shadow-xl"
>
  <div class="flex items-start justify-between gap-4">
    <div>
      <h1 id="add-relative-title" class="text-lg font-semibold text-stone-900">
        Add a relative
      </h1>
      <p class="mt-0.5 text-xs text-stone-500">
        Creates a placeholder node that they can claim later.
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
      <label for="anchor-person" class="block text-sm font-medium text-stone-700">
        Connected to
      </label>
      <select
        id="anchor-person"
        required
        bind:value={anchorPersonId}
        class="mt-1 block w-full rounded-lg border border-stone-300 bg-white px-3 py-2 text-sm focus:border-emerald-600 focus:outline-none focus:ring-2 focus:ring-emerald-600/20"
      >
        {#each people as person (person.id)}
          <option value={person.id}>{person.display_name || 'Unnamed'}</option>
        {/each}
      </select>
    </div>

    <fieldset>
      <legend class="text-sm font-medium text-stone-700">Relationship</legend>
      <div class="mt-1.5 grid grid-cols-3 gap-2">
        {#each [
          { value: 'parent', label: 'Parent' },
          { value: 'partner', label: 'Partner' },
          { value: 'child', label: 'Child' },
        ] as opt (opt.value)}
          <label
            class="flex cursor-pointer items-center justify-center rounded-lg border px-3 py-2 text-sm font-medium transition {relationship === opt.value
              ? 'border-emerald-600 bg-emerald-50 text-emerald-800'
              : 'border-stone-200 text-stone-700 hover:bg-stone-50'}"
          >
            <input
              type="radio"
              name="relationship"
              value={opt.value}
              bind:group={relationship}
              class="sr-only"
            />
            {opt.label}
          </label>
        {/each}
      </div>
    </fieldset>

    <div>
      <label for="relative-name" class="block text-sm font-medium text-stone-700">Name</label>
      <!-- svelte-ignore a11y_autofocus -->
      <input
        id="relative-name"
        type="text"
        required
        autofocus
        bind:value={displayName}
        placeholder="e.g. Grandma Priya"
        class="mt-1 block w-full rounded-lg border border-stone-300 px-3 py-2 text-sm focus:border-emerald-600 focus:outline-none focus:ring-2 focus:ring-emerald-600/20"
      />
    </div>

    <div class="space-y-2">
      <div class="flex items-center justify-between">
        <label for="birth-year" class="text-sm font-medium text-stone-700">
          Birth date <span class="font-normal text-stone-400">(optional)</span>
        </label>
        <select
          aria-label="Birth date precision"
          bind:value={birthPrecision}
          class="rounded-md border border-stone-300 bg-white px-2 py-1 text-xs text-stone-700"
        >
          <option value="year">Year only</option>
          <option value="month">Month & year</option>
          <option value="day">Exact day</option>
        </select>
      </div>

      <div class="grid grid-cols-3 gap-2">
        <input
          id="birth-year"
          type="text"
          inputmode="numeric"
          maxlength={4}
          bind:value={birthYear}
          placeholder="YYYY"
          class="rounded-lg border border-stone-300 px-3 py-2 text-sm focus:border-emerald-600 focus:outline-none focus:ring-2 focus:ring-emerald-600/20"
        />

        {#if birthPrecision === 'month' || birthPrecision === 'day'}
          <select
            aria-label="Birth month"
            bind:value={birthMonth}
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

        {#if birthPrecision === 'day'}
          <input
            aria-label="Birth day"
            type="text"
            inputmode="numeric"
            maxlength={2}
            bind:value={birthDay}
            placeholder="DD"
            class="rounded-lg border border-stone-300 px-3 py-2 text-sm focus:border-emerald-600 focus:outline-none focus:ring-2 focus:ring-emerald-600/20"
          />
        {/if}
      </div>
    </div>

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
        disabled={saving}
        class="rounded-lg bg-emerald-700 px-4 py-2 text-sm font-medium text-white hover:bg-emerald-800 disabled:opacity-50"
      >
        {saving ? 'Adding...' : 'Add Relative'}
      </button>
    </div>
  </form>
</dialog>
