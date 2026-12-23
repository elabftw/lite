<!--
This file is part of eLabFTW Desktop.
@author Nicolas CARPi / Deltablot
@author Moustapha Camara / Deltablot
@copyright 2026 Deltablot
@see https://www.elabftw.net Official website
SPDX-License-Identifier: GPL-3.0-or-later
-->
<script lang='ts'>
  import { onMount } from 'svelte';
  import { SvelteSet } from 'svelte/reactivity';
  import { ListElabftwInstances, ListRemoteEntries } from '../../../bindings/elabftw-lite/app';
  import type * as main from '../../../bindings/elabftw-lite/models';
  import { errorMessage, preventDefaultSubmit } from '../../utils/helpers';
  import Modal from '../Modal.svelte';

  type EntityType = 'experiment' | 'resource';
  type Props = {
    profileUuid: string;
    onClose: () => void;
    onConfigure: () => void;
    onImport: (instanceId: number, entityType: EntityType, remoteId: number) => Promise<void>;
  };
  let {profileUuid, onClose, onConfigure, onImport}: Props = $props();

  let instances = $state<main.ElabftwInstance[]>([]);
  let instanceId = $state(0);
  let entityType = $state<EntityType>('experiment');
  let search = $state('');
  let entries = $state<main.RemoteEntryOption[]>([]);
  let remoteId = $state(0);
  let instancesLoading = $state(true);
  let instancesError = $state('');
  let loading = $state(false);
  let importing = $state(false);
  let hasMore = $state(false);
  let searchError = $state('');
  let importError = $state('');
  let offset = 0;
  let requestId = 0;
  let searchTimer: ReturnType<typeof setTimeout> | undefined;
  let disposed = false;
  let resultsList: HTMLDivElement;
  let searchInput: HTMLInputElement;
  const pageSize = 50;
  const selectedEntry = $derived(entries.find(entry => entry.id === remoteId));

  function scheduleSearch(delay = 300): void {
    clearTimeout(searchTimer);
    const id = ++requestId;
    entries = [];
    remoteId = 0;
    offset = 0;
    hasMore = false;
    searchError = '';
    importError = '';
    loading = true;
    if (resultsList) resultsList.scrollTop = 0;
    // Wait until the bound instance/type values have been updated by Svelte.
    searchTimer = setTimeout(() => {
      searchTimer = undefined;
      void fetchPage(id, false);
    }, delay);
  }

  async function fetchPage(id: number, append: boolean): Promise<void> {
    if (disposed || id !== requestId) return;
    if (!instanceId || importing) {
      loading = false;
      return;
    }
    loading = true;
    searchError = '';
    try {
      const page = await ListRemoteEntries(profileUuid, instanceId, entityType, search.trim(), offset);
      if (disposed || id !== requestId) return;
      // Advance by the raw page length, even if the server returned a duplicate.
      offset += page.length;
      const seen = new SvelteSet(append ? entries.map(entry => entry.id) : []);
      const unique = page.filter(entry => {
        if (seen.has(entry.id)) return false;
        seen.add(entry.id);
        return true;
      });
      entries = append ? [...entries, ...unique] : unique;
      hasMore = page.length === pageSize;
    } catch (e: unknown) {
      if (!disposed && id === requestId) searchError = errorMessage(e);
    } finally {
      if (!disposed && id === requestId) loading = false;
    }
  }

  function loadMore(): void {
    if (loading || importing || !hasMore) return;
    void fetchPage(requestId, true);
  }

  async function loadInstances(): Promise<void> {
    instancesLoading = true;
    instancesError = '';
    try {
      const result = await ListElabftwInstances(profileUuid);
      if (disposed) return;
      instances = result;
      instanceId = instances[0]?.id ?? 0;
      if (instanceId) scheduleSearch(0);
    } catch (e: unknown) {
      if (!disposed) instancesError = errorMessage(e);
    } finally {
      if (!disposed) instancesLoading = false;
    }
  }

  async function importSelected(): Promise<void> {
    if (!instanceId || !selectedEntry || loading || importing || searchError) return;
    importing = true;
    importError = '';
    try {
      await onImport(instanceId, entityType, remoteId);
    } catch (e: unknown) {
      if (!disposed) importError = errorMessage(e);
    } finally {
      if (!disposed) importing = false;
    }
  }

  function clearSearch(): void {
    search = '';
    scheduleSearch(0);
    searchInput?.focus();
  }

  const handleSearch = preventDefaultSubmit(() => scheduleSearch(0));
  onMount(() => {
    void loadInstances();
    return () => {
      disposed = true;
      clearTimeout(searchTimer);
      ++requestId;
    };
  });
</script>

<Modal title='Import from eLabFTW' onClose={() => { if (!importing) onClose(); }}>
  <div class='grid gap-1'>
    <p>Select one remote entry to save locally, including its metadata, links and uploads for offline use.</p>
    {#if instancesLoading}
      <p class='description' role='status'>Loading instances...</p>
    {:else if instancesError}
      <p class='text-orange' role='alert'>{instancesError}</p>
      <button class='btn btn-secondary' type='button' onclick={loadInstances}>Retry</button>
    {:else if instances.length === 0}
      <p class='description'>Connect an eLabFTW instance before importing entries.</p>
      <button class='btn btn-secondary' type='button' onclick={onConfigure}>Configure eLabFTW instance</button>
    {:else}
      <div>
        <label for='import-instance'>eLabFTW instance</label>
        <select id='import-instance' class='input' bind:value={instanceId} disabled={importing}
                onchange={() => scheduleSearch(0)}>
          {#each instances as instance (instance.id)}
            <option value={instance.id}>{instance.siteUrl}</option>
          {/each}
        </select>
      </div>
      <div>
        <label for='import-type'>Entry type</label>
        <select id='import-type' class='input' bind:value={entityType} disabled={importing}
                onchange={() => scheduleSearch(0)}>
          <option value='experiment'>Experiments</option>
          <option value='resource'>Resources</option>
        </select>
      </div>
      <form class='remote-search' role='search' onsubmit={handleSearch}>
        <label for='remote-search'>Search remote entries</label>
        <div class='remote-search-field'>
          <svg aria-hidden='true' width='20' height='20' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><circle cx='11' cy='11' r='8'/><path d='m21 21-4.35-4.35'/></svg>
          <input id='remote-search' type='search' placeholder='Search by title or ID...'
                 bind:this={searchInput} bind:value={search} oninput={() => scheduleSearch()} disabled={importing} />
          {#if search}
            <button class='btn btn-quiet' type='button' aria-label='Clear search' disabled={importing} onclick={clearSearch}>
              <svg aria-hidden='true' width='18' height='18' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><path d='m6 6 12 12M18 6 6 18'/></svg>
            </button>
          {/if}
        </div>
      </form>
      <fieldset class='remote-results' disabled={loading || importing || !!searchError}>
        <legend>Select an entry</legend>
        <div class='remote-result-status' role='status' aria-live='polite' aria-atomic='true'>
          {#if loading}
            <span class='remote-spinner' aria-hidden='true'></span>
            {entries.length ? 'Loading more entries...' : 'Searching...'}
          {:else if searchError}
            Could not load entries.
          {:else if entries.length}
            {entries.length}{hasMore ? '+' : ''} {entries.length === 1 ? 'result' : 'results'}{search.trim() ? ` for “${search.trim()}”` : ''}
          {:else}
            No matching entries{search.trim() ? ` for “${search.trim()}”` : ''}.
          {/if}
        </div>
        {#if entries.length}
          <div class='remote-result-list' bind:this={resultsList} aria-busy={loading}>
            {#each entries as entry (entry.id)}
              <label class='remote-result-row' class:selected={remoteId === entry.id}>
                <input type='radio' name='remote-entry' value={entry.id} bind:group={remoteId}
                       onchange={() => { importError = ''; }} />
                <span class='remote-result-title'>{entry.title || 'Untitled'}</span>
                <span class='remote-result-id'>#{entry.id}</span>
              </label>
            {/each}
          </div>
        {:else if !loading && !searchError}
          <p class='description'>Try a different title or ID.</p>
        {/if}
      </fieldset>
      {#if searchError}
        <p class='text-orange' role='alert'>{searchError}</p>
        <button class='btn btn-secondary' type='button' onclick={() => entries.length ? loadMore() : scheduleSearch(0)}>Retry</button>
      {:else if hasMore}
        <button class='btn btn-secondary' type='button' disabled={loading || importing} onclick={loadMore}>
          {loading ? 'Loading...' : 'Load more entries'}
        </button>
      {/if}
      {#if selectedEntry}
        <p class='remote-selection' role='status'>Selected: <strong>{selectedEntry.title || 'Untitled'}</strong> (#{selectedEntry.id})</p>
      {/if}
    {/if}
    {#if importError}
      <p class='text-orange' role='alert'>{importError}</p>
    {/if}
  </div>
  {#snippet actions()}
    <button type='button' class='btn btn-secondary' disabled={importing} onclick={onClose}>Cancel</button>
    <button type='button' class='btn btn-primary' disabled={!selectedEntry || loading || importing || !!searchError}
            onclick={importSelected}>{importing ? 'Importing...' : 'Import entry'}</button>
  {/snippet}
</Modal>

<style>
  .remote-search {
    display: grid;
    gap: 0.4rem;
  }

  .remote-search-field {
    align-items: center;
    background: var(--surface);
    border: 1px solid var(--control-border);
    border-radius: 8px;
    color: var(--text-muted);
    display: flex;
    gap: 0.6rem;
    min-height: 44px;
    padding: 0 0.65rem;
  }

  .remote-search-field:focus-within {
    outline: 2px solid var(--focus);
    outline-offset: 2px;
  }

  .remote-search-field input {
    appearance: none;
    background: transparent;
    border: 0;
    color: var(--text);
    flex: 1;
    font: inherit;
    min-height: 44px;
    min-width: 0;
    outline: none;
    width: 100%;
  }

  .remote-search-field input::-webkit-search-cancel-button {
    appearance: none;
  }

  .remote-search-field .btn {
    min-height: 44px;
    min-width: 44px;
    padding: 0.4rem;
  }

  .remote-results {
    border: 0;
    margin: 0;
    min-width: 0;
    padding: 0;
  }

  .remote-results legend {
    color: var(--text-strong);
    font-size: 0.95rem;
    font-weight: 700;
    padding: 0;
  }

  .remote-result-status {
    align-items: center;
    color: var(--text-muted);
    display: flex;
    font-size: 0.9rem;
    gap: 0.5rem;
    margin: 0.5rem 0;
    min-height: 1.5rem;
    overflow-wrap: anywhere;
  }

  .remote-result-list {
    background: var(--surface);
    border: 1px solid var(--control-border);
    border-radius: 8px;
    max-height: min(16rem, 30dvh);
    overflow-y: auto;
  }

  .remote-result-row {
    align-items: center;
    border-bottom: 1px solid var(--border);
    cursor: pointer;
    display: grid;
    font-weight: 400;
    gap: 0.65rem;
    grid-template-columns: auto minmax(0, 1fr) auto;
    min-height: 48px;
    padding: 0.65rem;
  }

  .remote-result-row:last-child {
    border-bottom: 0;
  }

  .remote-result-row:hover {
    background: var(--surface-hover);
  }

  .remote-result-row.selected {
    background: var(--surface-selected);
  }

  .remote-result-row:focus-within {
    outline: 2px solid var(--focus);
    outline-offset: -2px;
  }

  .remote-result-row input {
    accent-color: var(--primary);
    height: 1rem;
    margin: 0;
    width: 1rem;
  }

  .remote-result-title {
    color: var(--text-strong);
    overflow-wrap: anywhere;
  }

  .remote-result-id {
    color: var(--text-muted);
    font-size: 0.85rem;
  }

  .remote-selection {
    color: var(--text-muted);
    font-size: 0.9rem;
    margin: 0;
    overflow-wrap: anywhere;
  }

  .remote-spinner {
    animation: remote-spin 0.75s linear infinite;
    border: 2px solid currentColor;
    border-radius: 50%;
    border-right-color: transparent;
    flex: none;
    height: 1rem;
    width: 1rem;
  }

  @keyframes remote-spin {
    to { transform: rotate(360deg); }
  }

  @media (prefers-reduced-motion: reduce) {
    .remote-spinner { animation: none; }
  }
</style>
