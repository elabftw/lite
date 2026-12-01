<!--
This file is part of eLabFTW lite.

@author Nicolas CARPi / Deltablot
@author Moustapha Camara / Deltablot
@copyright 2026 Deltablot
@see https://www.elabftw.net Official website
SPDX-License-Identifier: GPL-3.0-or-later
-->

<script lang='ts'>
  import { onMount, tick } from 'svelte';
  import {
    ListEntries,
    GetEntry,
    GetPreferredEditor,
    SaveEntry,
    UpdateEntry,
    DeleteEntry,
    LockProfile,
    PullEntryFromElabftw,
    ImportEntryFromElabftw,
    PushEntryToElabftw,
    PushAllEntriesToElabftw,
    ListEntryRemoteLinks,
    UnlinkEntryFromElabftw,
  } from '../../bindings/elabftw-lite/app';
  import type * as main from '../../bindings/elabftw-lite/models';
  import { autofocus, errorMessage, openExternalURL, preventDefaultSubmit, toRelativeTime } from '../utils/helpers';
  import ProfileSettings from './ProfileSelector/ProfileSettings.svelte';
  import InstancesPushModal from './Instances/InstancesPushModal.svelte';
  import EntryRemoteModal from './Instances/EntryRemoteModal.svelte';
  import EntryImportModal from './Instances/EntryImportModal.svelte';
  import Modal from './Modal.svelte';
  import MarkdownEditor from "./MarkdownEditor.svelte";
  import TinyMceEditor from "./TinyMceEditor.svelte";
  import { showAlert } from "./stores/alert.svelte";
  import UploadsPanel from './Uploads/UploadsPanel.svelte';
  import EntryReadonlyPanels from './EntryReadonlyPanels.svelte';
  import EntityTypeIcon from './EntityTypeIcon.svelte';
  import EntityCategoryStatus from './EntityCategoryStatus.svelte';

  type Props = {
    profileUuid: string;
    profileName: string;
    onLogout?: () => void;
  };

  type View = 'index' | 'editor' | 'profile';
  type PreferredEditor = 'tinymce' | 'markdown';

  let {profileUuid, profileName, onLogout}: Props = $props();

  let preferredEditor = $state<PreferredEditor>('tinymce');
  let preferencesReady = $state(false);
  let entryTitle = $state('');
  let entryMainText = $state('');
  let selectedEntry = $state<main.Entry | null>(null);
  const entryTags = $derived.by(() => {
    try {
      const details = JSON.parse(selectedEntry?.remoteDetails || '{}') as {tags?: unknown} | null;
      return typeof details?.tags === 'string' ? details.tags.split('|').filter(Boolean) : [];
    } catch {
      return [];
    }
  });
  let entryContentType = $state<1 | 2>(1);
  let entries = $state<main.EntrySummary[]>([]);
  type EntryFilter = 'all' | 'experiment' | 'resource';
  type EntrySort = 'recent' | 'oldest' | 'title-asc' | 'title-desc' | 'created';
  let entrySearch = $state('');
  let entryFilter = $state<EntryFilter>('all');
  let entrySort = $state<EntrySort>('recent');
  const visibleEntries = $derived.by(() => {
    const query = entrySearch.trim().toLocaleLowerCase();
    return entries
      .filter((entry) => (entryFilter === 'all' || entry.remoteType === entryFilter) &&
        (!query || (entry.title || '').toLocaleLowerCase().includes(query) || String(entry.id).includes(query)))
      .sort((a, b) => {
        if (entrySort === 'title-asc' || entrySort === 'title-desc') {
          const order = a.title.localeCompare(b.title, undefined, {sensitivity: 'base'});
          return entrySort === 'title-asc' ? order : -order;
        }
        const key = entrySort === 'created' ? 'createdAt' : 'modifiedAt';
        const difference = (Date.parse(b[key]) || 0) - (Date.parse(a[key]) || 0);
        return entrySort === 'oldest' ? -difference : difference;
      });
  });
  let view = $state<View>('index');
  let loading = $state(false);
  let currentEntryId = $state<number | null>(null); // null means a new entry, otherwise update the selected one
  let importModalOpen = $state(false);
  let pushModalOpen = $state(false);
  let pushMode = $state<'single' | 'all'>('single'); // from View of an entry, push a single entry. From list of entries, push all.
  let pushEntryId = $state<number | null>(null); // # currentEntryId. This is for the modal to push to eLab.
  let lastFailedPush = $state<{
    instanceId: number;
    entityType: 'experiment' | 'resource';
  } | null>(null);
  let remoteLinks = $state<main.EntryRemoteLink[]>([]);
  // The oldest link determines whether this local entry is an experiment or resource
  let linkedEntityType = $derived(
    remoteLinks[0]?.type === 'experiment' ? 'experiment'
      : remoteLinks[0]?.type === 'resource' ? 'resource' : null
  );
  let remoteModalMode = $state<'open' | 'pull' | 'unlink' | null>(null);
  let remoteActionInProgress = $state(false);
  // Recreate the uploads panel after a pull to load the replacement files
  let uploadsRefreshKey = $state(0);
  let entryInfoExpanded = $state(true);
  let mobileProfileOpen = $state(false);
  let desktopProfileOpen = $state(false);
  let mobileGlobalActionsOpen = $state(false);
  type DeleteTarget = {id: number; title: string};
  let selectedEntryIds = $state<number[]>([]);
  let selectionMode = $state(false);
  const selectedVisibleEntries = $derived(visibleEntries.filter(entry => selectedEntryIds.includes(entry.id)));
  const allVisibleSelected = $derived(visibleEntries.length > 0 && selectedVisibleEntries.length === visibleEntries.length);
  let entriesToDelete = $state<DeleteTarget[]>([]);
  let deleteFromEditor = $state(false);
  let desktopEntryActionsOpen = $state(false);
  let openingEntry = $state(false);
  let deletingEntry = $state(false);
  let savingEntry = $state(false);
  let pendingLeave = $state<'index' | 'logout' | null>(null);
  let savedDraft = $state<{title: string; body: string; contentType: 1 | 2}>({
    title: '', body: '', contentType: 1,
  });
  let profileSettingsReturnView = $state<'index' | 'editor'>('index');
  let keyboardVisible = $state(false);
  let online = $state(true);
  let entriesScrollY = 0;
  const hasUnsavedChanges = $derived(
    (view === 'editor' || (view === 'profile' && profileSettingsReturnView === 'editor')) &&
    (entryTitle !== savedDraft.title ||
      entryMainText !== savedDraft.body ||
      entryContentType !== savedDraft.contentType)
  );

  async function finishNavigation(target: 'index' | 'logout'): Promise<void> {
    if (target === 'index') {
      await refreshEntries();
      showAlert(null);
      view = 'index';
      await tick();
      window.scrollTo(0, entriesScrollY);
    } else {
      try {
        await LockProfile();
        onLogout?.();
      } catch (e: unknown) {
        showAlert({type: 'error', message: errorMessage(e)});
      }
    }
  }

  function discardAndLeave(): void {
    const target = pendingLeave;
    pendingLeave = null;
    if (target) void finishNavigation(target);
  }

  async function saveAndLeave(): Promise<void> {
    const target = pendingLeave;
    if (!target) return;
    if (await saveOrUpdateEntry() && !hasUnsavedChanges) {
      pendingLeave = null;
      await finishNavigation(target);
    }
  }

  // Load the preferred editor from this profile's SQLite settings
  async function loadPreferences(): Promise<void> {
    try {
      const editor = await GetPreferredEditor(profileUuid);
      preferredEditor = editor === 'markdown' ? 'markdown' : 'tinymce';
    } catch (e: unknown) {
      showAlert({type: 'error', message: errorMessage(e)});
    } finally {
      preferencesReady = true;
    }
  }

  async function loadEntry(id: number, requireEditor = false): Promise<void> {
    const entry = await GetEntry(profileUuid, id);
    const links = await ListEntryRemoteLinks(profileUuid, id);
    // Ignore stale responses if the user has opened another entry
    if (currentEntryId !== id || (requireEditor && view !== 'editor')) return;
    entryTitle = entry.title;
    entryMainText = entry.body;
    selectedEntry = entry;
    entryContentType = entry.contentType === 2 ? 2 : 1;
    savedDraft = {title: entry.title, body: entry.body, contentType: entryContentType};
    remoteLinks = links;
  }

  async function openEntry(id: number): Promise<void> {
    if (entriesToDelete.length || openingEntry) return;
    openingEntry = true;
    clearEntrySelection();
    if (view === 'index') entriesScrollY = window.scrollY;
    showAlert(null);
    currentEntryId = id;
    try {
      await loadEntry(id);
      view = 'editor';
    } catch (e: unknown) {
      showAlert({type: 'error', message: errorMessage(e)});
    } finally {
      openingEntry = false;
    }
  }

  async function refreshEntries(): Promise<void> {
    loading = true;
    try {
      entries = await ListEntries(profileUuid);
      selectedEntryIds = selectedEntryIds.filter(id => entries.some(entry => entry.id === id));
    } catch (e: unknown) {
      console.error(e);
      showAlert({type: 'error', message: errorMessage(e)});
    } finally {
      loading = false;
    }
  }

  async function openIndex(): Promise<void> {
    if (entriesToDelete.length || openingEntry) return;
    clearEntrySelection();
    if (hasUnsavedChanges) {
      pendingLeave = 'index';
      return;
    }
    await finishNavigation('index');
  }

  async function logout(): Promise<void> {
    if (entriesToDelete.length || openingEntry) return;
    if (hasUnsavedChanges) {
      pendingLeave = 'logout';
      return;
    }
    await finishNavigation('logout');
  }

  // Start a blank entry using the profile's preferred editor
  function openEditor(): void {
    if (entriesToDelete.length || openingEntry) return;
    clearEntrySelection();
    if (view === 'index') entriesScrollY = window.scrollY;
    view = 'editor';
    entryTitle = '';
    entryMainText = '';
    selectedEntry = null;
    entryContentType = preferredEditor === 'markdown' ? 2 : 1;
    savedDraft = {title: '', body: '', contentType: entryContentType};
    showAlert(null);
    currentEntryId = null;
    remoteLinks = [];
  }

  // Save a new entry or update the selected one
  async function saveOrUpdateEntry(): Promise<boolean> {
    if (savingEntry) return false;
    if (!entryTitle.trim()) {
      showAlert({type: 'warning', message: 'Enter a title before saving.'});
      return false;
    }
    const snapshot = {title: entryTitle, body: entryMainText, contentType: entryContentType};
    savingEntry = true;
    showAlert({type: 'info', message: currentEntryId ? 'Updating...' : 'Saving...'});
    try {
      if (currentEntryId) {
        await UpdateEntry(profileUuid, currentEntryId, snapshot.title, snapshot.body, snapshot.contentType);
        remoteLinks = await ListEntryRemoteLinks(profileUuid, currentEntryId);
        showAlert({type: 'success', message: 'Entry updated ✔'});
      } else {
        const id = await SaveEntry(profileUuid, snapshot.title, snapshot.body, snapshot.contentType);
        currentEntryId = id;
        showAlert({type: 'success', message: `Saved with id ${id} ✔`});
      }
      savedDraft = snapshot;
      await refreshEntries();
      if (currentEntryId) selectedEntry = await GetEntry(profileUuid, currentEntryId);
      return true;
    } catch (e: unknown) {
      showAlert({type: 'error', message: errorMessage(e)});
      return false;
    } finally {
      savingEntry = false;
    }
  }

  function openProfileSettings(): void {
    if (entriesToDelete.length || openingEntry) return;
    clearEntrySelection();
    showAlert(null);
    if (view !== 'profile') profileSettingsReturnView = view;
    view = 'profile';
  }

  function closeProfileSettings(): void {
    showAlert(null);
    view = profileSettingsReturnView;
  }

  // Uploads need a saved entry ID before they can be attached
  async function ensureEntrySaved(): Promise<number | null> {
    if (!currentEntryId) await saveOrUpdateEntry();
    return currentEntryId;
  }

  function clearEntrySelection(): void {
    selectedEntryIds = [];
    selectionMode = false;
    desktopEntryActionsOpen = false;
  }

  function toggleEntrySelection(id: number): void {
    selectedEntryIds = selectedEntryIds.includes(id)
      ? selectedEntryIds.filter(selected => selected !== id)
      : [...selectedEntryIds, id];
  }

  function toggleVisibleSelection(): void {
    selectedEntryIds = allVisibleSelected ? [] : visibleEntries.map(entry => entry.id);
  }

  function setEntryFilter(filter: EntryFilter): void {
    if (filter !== entryFilter) clearEntrySelection();
    entryFilter = filter;
  }

  function requestDeleteEntries(targets: DeleteTarget[], fromEditor = false): void {
    if (!targets.length || entriesToDelete.length || deletingEntry || openingEntry) return;
    showAlert(null);
    // Snapshot the exact local IDs confirmed by the user, never a live filter.
    entriesToDelete = targets.map(({id, title}) => ({id, title}));
    deleteFromEditor = fromEditor;
  }

  function cancelDeleteEntries(): void {
    if (deletingEntry) return;
    entriesToDelete = [];
    deleteFromEditor = false;
  }

  async function confirmDeleteEntries(): Promise<void> {
    if (!entriesToDelete.length || deletingEntry) return;
    deletingEntry = true;
    const targets = [...entriesToDelete];
    const fromEditor = deleteFromEditor;
    const deleted: number[] = [];
    const failures: string[] = [];
    try {
      // Reuse the existing local deletion API sequentially, including upload cleanup.
      for (const target of targets) {
        try {
          await DeleteEntry(profileUuid, target.id);
          deleted.push(target.id);
        } catch (e: unknown) {
          failures.push(errorMessage(e));
        }
      }
      entries = entries.filter(entry => !deleted.includes(entry.id));
      selectedEntryIds = selectedEntryIds.filter(id => !deleted.includes(id));
      if (!selectedEntryIds.length) clearEntrySelection();
      if (fromEditor && deleted.length) {
        currentEntryId = null;
        selectedEntry = null;
        remoteLinks = [];
        view = 'index';
        await tick();
        window.scrollTo(0, entriesScrollY);
      }
      if (failures.length) {
        showAlert({type: 'error', message: `Deleted ${deleted.length} of ${targets.length} entries. ${failures.length} failed: ${failures[0]}`});
      } else {
        showAlert({type: 'success', message: deleted.length === 1 ? 'Entry deleted.' : `${deleted.length} entries deleted.`});
      }
    } finally {
      deletingEntry = false;
      cancelDeleteEntries();
    }
  }

  const handleSubmit = preventDefaultSubmit(async () => { await saveOrUpdateEntry(); });

  onMount(() => {
    if (window.matchMedia('(max-width: 720px)').matches) entryInfoExpanded = false;
    showAlert(null);
    void refreshEntries();
    void loadPreferences();

    const updateConnectivity = () => { online = navigator.onLine; };
    // TinyMCE keeps its iframe focused after iOS dismisses the keyboard. Track
    // the actual available viewport height rather than focus on a touch device.
    let fullViewportHeight = window.visualViewport?.height ?? window.innerHeight;
    let viewportWidth = window.visualViewport?.width ?? window.innerWidth;
    const updateKeyboard = () => {
      const viewport = window.visualViewport;
      const height = viewport?.height ?? window.innerHeight;
      const width = viewport?.width ?? window.innerWidth;
      // Recalibrate after an orientation change; support Android WebViews that
      // resize the layout viewport as well as iOS visual-viewport resizing.
      if (Math.abs(width - viewportWidth) > 80) {
        viewportWidth = width;
        fullViewportHeight = height;
      }
      fullViewportHeight = Math.max(fullViewportHeight, height);
      const editing = document.activeElement?.matches('input, textarea, select, iframe, [contenteditable="true"]');
      keyboardVisible = Boolean(window.matchMedia('(max-width: 720px)').matches && editing &&
        fullViewportHeight - height > 140);
    };
    const updateKeyboardAfterBlur = () => { window.requestAnimationFrame(updateKeyboard); };
    let touchStart: {x: number; y: number} | null = null;
    const touchBegin = (event: TouchEvent) => {
      touchStart = null;
      if (event.touches.length !== 1 || !window.matchMedia('(max-width: 720px)').matches ||
        !/iPhone|iPad|iPod/.test(navigator.userAgent) || event.touches[0].clientX > 28 ||
        event.target instanceof Element && event.target.closest('input, textarea, select, button, a, [contenteditable], .tox-tinymce, .CodeMirror, .mobile-app-nav')) return;
      touchStart = {x: event.touches[0].clientX, y: event.touches[0].clientY};
    };
    const touchEnd = (event: TouchEvent) => {
      if (!touchStart || event.changedTouches.length !== 1) return;
      const dx = event.changedTouches[0].clientX - touchStart.x;
      const dy = Math.abs(event.changedTouches[0].clientY - touchStart.y);
      touchStart = null;
      if (dx > 90 && dy < dx * 0.55) {
        window.dispatchEvent(new Event('elabftw:native-back', {cancelable: true}));
      }
    };
    const beforeUnload = (event: BeforeUnloadEvent) => {
      if (!hasUnsavedChanges) return;
      event.preventDefault();
      event.returnValue = '';
    };
    const nativeBack = (event: Event) => {
      if (pendingLeave) {
        event.preventDefault();
        pendingLeave = null;
      } else if (entriesToDelete.length) {
        event.preventDefault();
        cancelDeleteEntries();
      } else if (importModalOpen || pushModalOpen || remoteModalMode) {
        // Do not navigate behind an open dialog.
        event.preventDefault();
      } else if (mobileProfileOpen || mobileGlobalActionsOpen || desktopProfileOpen || desktopEntryActionsOpen) {
        event.preventDefault();
        mobileProfileOpen = false;
        mobileGlobalActionsOpen = false;
        desktopProfileOpen = false;
        desktopEntryActionsOpen = false;
      } else if (view === 'index' && (selectionMode || selectedEntryIds.length)) {
        event.preventDefault();
        clearEntrySelection();
      } else if (view === 'profile') {
        event.preventDefault();
        closeProfileSettings();
      } else if (view === 'editor') {
        event.preventDefault();
        void openIndex();
      }
    };
    updateConnectivity();
    window.addEventListener('online', updateConnectivity);
    window.addEventListener('offline', updateConnectivity);
    window.addEventListener('beforeunload', beforeUnload);
    window.addEventListener('elabftw:native-back', nativeBack);
    window.addEventListener('focusin', updateKeyboard);
    window.addEventListener('focusout', updateKeyboardAfterBlur);
    window.visualViewport?.addEventListener('resize', updateKeyboard);
    window.visualViewport?.addEventListener('scroll', updateKeyboard);
    window.addEventListener('resize', updateKeyboard);
    window.addEventListener('touchstart', touchBegin, {passive: true});
    window.addEventListener('touchend', touchEnd, {passive: true});

    return () => {
      window.removeEventListener('online', updateConnectivity);
      window.removeEventListener('offline', updateConnectivity);
      window.removeEventListener('beforeunload', beforeUnload);
      window.removeEventListener('elabftw:native-back', nativeBack);
      window.removeEventListener('focusin', updateKeyboard);
      window.removeEventListener('focusout', updateKeyboardAfterBlur);
      window.visualViewport?.removeEventListener('resize', updateKeyboard);
      window.visualViewport?.removeEventListener('scroll', updateKeyboard);
      window.removeEventListener('resize', updateKeyboard);
      window.removeEventListener('touchstart', touchBegin);
      window.removeEventListener('touchend', touchEnd);
    };
  });

  async function confirmImport(instanceId: number, entityType: 'experiment' | 'resource', remoteId: number): Promise<void> {
    const result = await ImportEntryFromElabftw(profileUuid, instanceId, entityType, remoteId);
    importModalOpen = false;
    await refreshEntries();
    const warning = result.warnings?.length ? ` Warning: ${result.warnings.join(' ')}` : '';
    showAlert({
      type: result.warnings?.length ? 'warning' : 'success',
      message: `Imported ${result.type} #${result.remoteId} as local entry #${result.localId} ✔${warning}`,
    });
  }

  // modal helpers
  function openPushModal(mode: 'single' | 'all', entryId: number | null = null): void {
    if (mode === 'single' && hasUnsavedChanges) {
      showAlert({type: 'warning', message: 'Save changes before pushing to eLabFTW.'});
      return;
    }
    pushMode = mode;
    pushEntryId = entryId;
    showAlert(null);
    pushModalOpen = true;
  }

  function closePushModal(): void {
    pushModalOpen = false;
    lastFailedPush = null;
  }

  function openRemoteModal(mode: 'open' | 'pull' | 'unlink'): void {
    if (remoteLinks.length === 0) return;
    if (mode === 'pull' && hasUnsavedChanges) {
      showAlert({type: 'warning', message: 'Save changes before pulling remote content.'});
      return;
    }
    showAlert(null);
    if (mode === 'open' && remoteLinks.length === 1) {
      openExternalURL(remoteLinks[0].url);
      return;
    }
    remoteModalMode = mode;
  }

  function closeRemoteModal(): void {
    if (remoteActionInProgress) return;
    remoteModalMode = null;
  }

  async function confirmPull(link: main.EntryRemoteLink): Promise<void> {
    if (hasUnsavedChanges) {
      showAlert({type: 'warning', message: 'Save changes before pulling remote content.'});
      return;
    }
    const entryId = currentEntryId;
    if (entryId === null) {
      showAlert({type: 'error', message: 'No entry selected.'});
      return;
    }
    if (remoteActionInProgress) return;
    remoteActionInProgress = true;

    try {
      const result = await PullEntryFromElabftw(
        profileUuid,
        entryId,
        link.instanceId,
        link.type,
      );

      // Ignore a pull result if another entry is now selected
      if (currentEntryId !== entryId || view !== 'editor') {
        remoteModalMode = null;
        return;
      }

      await loadEntry(entryId, true);
      if (currentEntryId !== entryId || view !== 'editor') {
        remoteModalMode = null;
        return;
      }
      uploadsRefreshKey += 1;
      await refreshEntries();

      const warning = result.warnings?.length ? ` Warning: ${result.warnings.join(' ')}` : '';
      showAlert({
        type: result.warnings?.length ? 'warning' : 'success',
        message: `Pulled ${result.type} #${result.remoteId} and replaced the local entry ✔${warning}`,
      });
      remoteModalMode = null;
    } catch (e: unknown) {
      showAlert({type: 'error', message: errorMessage(e)});
    } finally {
      remoteActionInProgress = false;
    }
  }

  async function confirmUnlink(link: main.EntryRemoteLink): Promise<void> {
    const entryId = currentEntryId;
    if (entryId === null || remoteActionInProgress) return;
    remoteActionInProgress = true;

    try {
      await UnlinkEntryFromElabftw(profileUuid, entryId, link.instanceId, link.remoteId, link.type);
      remoteModalMode = null;
      if (currentEntryId !== entryId || view !== 'editor') return;

      remoteLinks = await ListEntryRemoteLinks(profileUuid, entryId);
      selectedEntry = await GetEntry(profileUuid, entryId);
      await refreshEntries();
      showAlert({type: 'success', message: 'Entry unlinked from eLabFTW ✔'});
    } catch (e: unknown) {
      showAlert({type: 'error', message: errorMessage(e)});
    } finally {
      remoteActionInProgress = false;
    }
  }

  async function confirmPush(
    instanceId: number,
    entityType: 'experiment' | 'resource',
    force = false,
  ): Promise<void> {
    try {
      if (pushMode === 'all') {
        const results = await PushAllEntriesToElabftw(profileUuid, instanceId, entityType, force);
        showAlert({type: 'success', message: `Pushed ${results.length} entries ✔`});
      } else {
        if (!pushEntryId) {
          showAlert({type: 'error', message: 'No entry selected.'});
          return;
        }

        const result = await PushEntryToElabftw(profileUuid, pushEntryId, instanceId, entityType, force);
        remoteLinks = await ListEntryRemoteLinks(profileUuid, currentEntryId);
        const warning = result.uploadWarnings?.length ? ` Upload warning: ${result.uploadWarnings.join(' ')}` : '';

        showAlert({
          type: result.uploadWarnings?.length ? 'warning' : 'success',
          message: `Entry ${result.action} as ${result.type} #${result.remoteId} ✔${warning}`,
        });
      }

      lastFailedPush = null;
      pushModalOpen = false;
    } catch (e: unknown) {
      const message = errorMessage(e);
      // warning if remote data is more recent than lite
      if (message.includes('was modified after your last sync')) {
        lastFailedPush = { instanceId, entityType };
        showAlert({ type: 'warning', message });
      } else {
        lastFailedPush = null;
        showAlert({ type: 'error', message });
      }
    }
  }
</script>

<!-- when using editor, the container becomes larger (side panel with uploads/metadata appears) -->
<div class='container' class:editor-container={view === 'editor'} class:entries-workspace={view === 'index'}>
  <header class='app-header flex justify-between items-center mb-2' class:border-bottom={view === 'profile'} inert={entriesToDelete.length > 0}>
    <div class='w-100 text-ellipsis'>
      {#if view === 'index'}
        <h1>Entries</h1>
      {:else if view === 'editor'}
        <div class='flex items-center gap-1'>
          {#if linkedEntityType}
            <h1 class='text-info'><span aria-hidden='true'><EntityTypeIcon type={linkedEntityType} /></span></h1>
          {/if}
          <div class='grid'>
            <h1 class='text-ellipsis'>{entryTitle.trim() || 'Untitled entry'}</h1>
            <EntityCategoryStatus remoteDetails={selectedEntry?.remoteDetails} />
            {#if entryTags.length}
              <div class='entry-tag-list mt-1'>
                {#each entryTags as tag, i (i)}
                  <span class='entry-tag'>{tag}</span>
                {/each}
              </div>
            {/if}
            {#if hasUnsavedChanges}
              <span class='entry-draft-status' role='status'>● Unsaved changes</span>
            {:else if currentEntryId !== null}
              <span class='entry-saved-status' role='status'>✓ Saved locally</span>
            {/if}
          </div>
        </div>
      {:else} <!-- view === 'profile' -->
        <h1>Profile settings</h1>
        <h2>Manage preferences for {profileName}.</h2>
      {/if}
    </div>

    {#if view === 'index'}
      <button type='button' class='btn btn-quiet workspace-select-toggle'
        aria-label={selectionMode || selectedEntryIds.length ? 'Cancel selection' : 'Select entries'}
        aria-pressed={selectionMode || selectedEntryIds.length > 0} disabled={loading || openingEntry || !visibleEntries.length}
        onclick={() => { if (selectionMode || selectedEntryIds.length) clearEntrySelection(); else selectionMode = true; }}>
        {#if selectionMode || selectedEntryIds.length}
          <svg aria-hidden='true' width='20' height='20' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><path d='m6 6 12 12M18 6 6 18'/></svg>
        {:else}
          <svg aria-hidden='true' width='20' height='20' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><path d='m3 6 2 2 4-4M3 14l2 2 4-4M12 6h9M12 14h9M12 20h9'/></svg>
        {/if}
      </button>
    {/if}
    <div class='profile-actions flex gap-1 items-center'>
      <details class='desktop-profile-menu' bind:open={desktopProfileOpen}>
        <summary class='profile-pill flex items-center' aria-label={`Profile menu for ${profileName}`}>
          <span class='profile-avatar'>{profileName.slice(0, 2).toUpperCase()}</span>
          <span class='text-strong'>{profileName}</span>
          <svg class='desktop-profile-chevron' aria-hidden='true' width='16' height='16' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><path d='m6 9 6 6 6-6'/></svg>
        </summary>
        <div class='desktop-profile-popover'>
          <button type='button' disabled={!preferencesReady || view === 'profile'}
            onclick={() => { desktopProfileOpen = false; openProfileSettings(); }}>
            <svg aria-hidden='true' width='19' height='19' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><circle cx='12' cy='12' r='3'/><path d='M19.4 15a1.7 1.7 0 0 0 .34 1.88l.06.06-1.9 1.9-.06-.06A1.7 1.7 0 0 0 16 18.4l-.3.12V21h-2.7v-2.48L12 18.4l-1 .12V21H8.3v-2.48l-.3-.12a1.7 1.7 0 0 0-1.88.34l-.06.06-1.9-1.9.06-.06A1.7 1.7 0 0 0 4.6 15L4.48 14H2v-2.7h2.48l.12-.3a1.7 1.7 0 0 0-.34-1.88L4.2 9.06l1.9-1.9.06.06A1.7 1.7 0 0 0 8 7.6l.3-.12V5H11v2.48l1 .12 1-.12V5h2.7v2.48l.3.12a1.7 1.7 0 0 0 1.88-.34l.06-.06 1.9 1.9-.06.06A1.7 1.7 0 0 0 19.4 11l.12.3H22V14h-2.48z'/></svg>
            Settings
          </button>
          <button type='button' onclick={() => { desktopProfileOpen = false; void logout(); }}>
            <svg aria-hidden='true' width='19' height='19' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><path d='M10 17l5-5-5-5m5 5H3m9-9h8v18h-8'/></svg>
            Logout
          </button>
        </div>
      </details>
    </div>
  </header>
  {#if !online}
    <p class='offline-status' role='status'>Offline: local entries remain available. Remote actions need a connection.</p>
  {/if}

  <!-- VIEW MODE -->
  <!-- Navigation appears only on phone-sized screens; the desktop header is unchanged. -->
  <nav class='mobile-app-nav' class:keyboard-visible={keyboardVisible} class:with-primary-action={view === 'editor'} aria-label='Main navigation' inert={entriesToDelete.length > 0}>
    {#if view !== 'index'}
      <button type='button' aria-label='Back'
        onclick={() => { mobileProfileOpen = false; mobileGlobalActionsOpen = false; if (view === 'profile') closeProfileSettings(); else void openIndex(); }}>
        <svg aria-hidden='true' width='21' height='21' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'><path d='m15 18-6-6 6-6'/></svg>
        <span>Back</span>
      </button>
    {/if}
    <button type='button' class:active={view === 'index'} aria-current={view === 'index' ? 'page' : undefined}
      onclick={() => { mobileProfileOpen = false; mobileGlobalActionsOpen = false; void openIndex(); }}>
      <svg aria-hidden='true' width='21' height='21' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'><path d='m3 10 9-7 9 7v10a1 1 0 0 1-1 1h-5v-7H9v7H4a1 1 0 0 1-1-1z'/></svg>
      <span>Entries</span>
    </button>
    {#if view === 'index'}
      <button type='button' class='mobile-primary-action' disabled={!preferencesReady}
        onclick={() => { mobileProfileOpen = false; mobileGlobalActionsOpen = false; openEditor(); }}>
        <svg aria-hidden='true' width='21' height='21' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><path d='M12 5v14M5 12h14'/></svg>
        <span>Create entry</span>
      </button>
    {:else if view === 'editor'}
      <button class='mobile-primary-action' type='submit' form='entry-editor-form' disabled={savingEntry}
        onclick={() => { mobileProfileOpen = false; mobileGlobalActionsOpen = false; }}>
        <svg aria-hidden='true' width='21' height='21' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><path d='M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11l5 5v11a2 2 0 0 1-2 2z'/><path d='M17 21v-8H7v8M7 3v5h8'/></svg>
        <span>Save entry</span>
      </button>
    {/if}
    <details class='mobile-global-actions-menu' bind:open={mobileGlobalActionsOpen}>
      <summary aria-label='Actions menu' onclick={() => mobileProfileOpen = false}>
        <svg aria-hidden='true' width='21' height='21' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2' stroke-linecap='round'><circle cx='5' cy='12' r='1'/><circle cx='12' cy='12' r='1'/><circle cx='19' cy='12' r='1'/></svg>
        <span>Actions</span>
      </summary>
      <div class='mobile-global-actions-popover'>
        {#if view === 'index'}
          <button type='button' onclick={() => { mobileGlobalActionsOpen = false; showAlert(null); importModalOpen = true; }}>
            <svg aria-hidden='true' width='19' height='19' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><path d='M12 3v12m-5-5 5 5 5-5M5 20h14'/></svg>
            Import from eLabFTW
          </button>
          <button type='button' disabled={entries.length === 0} onclick={() => { mobileGlobalActionsOpen = false; openPushModal('all'); }}>
            <svg aria-hidden='true' width='19' height='19' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><path d='M12 21V6m-5 5 5-5 5 5M5 3h14'/></svg>
            Push all to eLabFTW
          </button>
        {:else if view === 'editor'}
        {#if remoteLinks.length > 0}
          <button type='button' onclick={() => { mobileGlobalActionsOpen = false; openRemoteModal('open'); }}>
            <svg aria-hidden='true' width='19' height='19' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><path d='M14 3h7v7M10 14 21 3M21 13v7H3V3h7'/></svg>
            Open in eLabFTW
          </button>
          <button type='button' onclick={() => { mobileGlobalActionsOpen = false; openRemoteModal('pull'); }}>
            <svg aria-hidden='true' width='19' height='19' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><path d='M12 3v15m-5-5 5 5 5-5M5 21h14'/></svg>
            Pull from eLabFTW
          </button>
          <button type='button' onclick={() => { mobileGlobalActionsOpen = false; openRemoteModal('unlink'); }}>
            <svg aria-hidden='true' width='19' height='19' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><path d='m17 7 4-4M3 21l4-4M9 15l6-6M6 12l-1 1a4 4 0 0 0 6 6l1-1m0-12 1-1a4 4 0 0 1 6 6l-1 1'/></svg>
            Unlink entry
          </button>
        {/if}
        <button type='button' disabled={!currentEntryId} onclick={() => { mobileGlobalActionsOpen = false; openPushModal('single', currentEntryId); }}>
          <svg aria-hidden='true' width='19' height='19' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><path d='M12 21V6m-5 5 5-5 5 5M5 3h14'/></svg>
          Push to eLabFTW
        </button>
        <button type='button' class='workspace-editor-delete' disabled={currentEntryId === null || savingEntry || remoteActionInProgress}
          onclick={() => { mobileGlobalActionsOpen = false; if (currentEntryId !== null) requestDeleteEntries([{id: currentEntryId, title: entryTitle}], true); }}>
          <svg aria-hidden='true' width='19' height='19' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><path d='M3 6h18M8 6V3h8v3M5 6l1 15h12l1-15M10 10v7M14 10v7'/></svg>
          Delete local entry
        </button>
        {:else}
          <p class='mobile-menu-hint'>Nothing to do here yet.</p>
        {/if}
      </div>
    </details>
    <details class='mobile-profile-menu' class:active={view === 'profile'} bind:open={mobileProfileOpen}>
      <summary aria-label='Profile menu' onclick={() => mobileGlobalActionsOpen = false}>
        <svg aria-hidden='true' width='21' height='21' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'><circle cx='12' cy='8' r='4'/><path d='M4 21v-2a8 8 0 0 1 16 0v2'/></svg>
        <span>Profile</span>
      </summary>
      <div class='mobile-profile-popover'>
        <p class='mobile-profile-name'><span class='mobile-profile-initials'>{profileName.slice(0, 2).toUpperCase()}</span>{profileName}</p>
        <button type='button' disabled={!preferencesReady || view === 'profile'}
          onclick={() => { mobileProfileOpen = false; openProfileSettings(); }}>
          <svg aria-hidden='true' width='19' height='19' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><circle cx='12' cy='12' r='3'/><path d='M19.4 15a1.7 1.7 0 0 0 .34 1.88l.06.06-1.9 1.9-.06-.06A1.7 1.7 0 0 0 16 18.4l-.3.12V21h-2.7v-2.48L12 18.4l-1 .12V21H8.3v-2.48l-.3-.12a1.7 1.7 0 0 0-1.88.34l-.06.06-1.9-1.9.06-.06A1.7 1.7 0 0 0 4.6 15L4.48 14H2v-2.7h2.48l.12-.3a1.7 1.7 0 0 0-.34-1.88L4.2 9.06l1.9-1.9.06.06A1.7 1.7 0 0 0 8 7.6l.3-.12V5H11v2.48l1 .12 1-.12V5h2.7v2.48l.3.12a1.7 1.7 0 0 0 1.88-.34l.06-.06 1.9 1.9-.06.06A1.7 1.7 0 0 0 19.4 11l.12.3H22V14h-2.48z'/></svg>
          Settings
        </button>
        <button type='button' onclick={() => { mobileProfileOpen = false; void logout(); }}>
          <svg aria-hidden='true' width='19' height='19' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'><path d='M10 17l5-5-5-5m5 5H3m9-9h8v18h-8'/></svg>
          Logout
        </button>
      </div>
    </details>
  </nav>

  {#if view === 'index'}
    <section class='workspace-list' class:selection-mode={selectionMode || selectedEntryIds.length > 0} aria-label='Entries' inert={entriesToDelete.length > 0 || openingEntry}>
      <div class='workspace-toolbar'>
        <label class='workspace-search'>
          <svg aria-hidden='true' width='20' height='20' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><circle cx='11' cy='11' r='8'/><path d='m21 21-4.35-4.35'/></svg>
          <input type='search' placeholder='Search entries...' aria-label='Search entries' bind:value={entrySearch} oninput={clearEntrySelection} />
        </label>
        <div class='workspace-desktop-actions'>
          <button class='btn btn-secondary' type='button' aria-label='Import from eLabFTW' title='Import from eLabFTW' onclick={() => { showAlert(null); importModalOpen = true; }}>
            <svg aria-hidden='true' width='18' height='18' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><path d='M12 16V4m-5 7 5 5 5-5M5 20h14'/></svg>
            Import
          </button>
          <button class='btn btn-primary' type='button' onclick={openEditor} disabled={!preferencesReady}>+ Create entry</button>
          <details class='workspace-more' bind:open={desktopEntryActionsOpen}>
            <summary class='btn btn-quiet' aria-label='More entry actions' title='More entry actions'>
              <svg aria-hidden='true' width='20' height='20' viewBox='0 0 24 24' fill='currentColor'><circle cx='5' cy='12' r='1.5'/><circle cx='12' cy='12' r='1.5'/><circle cx='19' cy='12' r='1.5'/></svg>
            </summary>
            <div class='desktop-profile-popover'>
              <button type='button' disabled={!entries.length} onclick={() => { desktopEntryActionsOpen = false; openPushModal('all'); }}>Push all to eLabFTW</button>
            </div>
          </details>
        </div>
      </div>
      <div class='workspace-filters'>
        <div class='workspace-tabs' role='group' aria-label='Filter entries'>
          <button type='button' class:active={entryFilter === 'all'} aria-pressed={entryFilter === 'all'} onclick={() => setEntryFilter('all')}>All</button>
          <button type='button' class:active={entryFilter === 'experiment'} aria-pressed={entryFilter === 'experiment'} onclick={() => setEntryFilter('experiment')}>Experiments</button>
          <button type='button' class:active={entryFilter === 'resource'} aria-pressed={entryFilter === 'resource'} onclick={() => setEntryFilter('resource')}>Resources</button>
        </div>
        <label class='workspace-sort'>
          <svg aria-hidden='true' width='18' height='18' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><path d='M3 6h18M3 12h12M3 18h6'/></svg>
          <select class='input' aria-label='Sort entries' title='Sort entries' bind:value={entrySort}>
            <option value='recent'>Last edited</option>
            <option value='oldest'>Oldest edited</option>
            <option value='created'>Recently created</option>
            <option value='title-asc'>Title A-Z</option>
            <option value='title-desc'>Title Z-A</option>
          </select>
        </label>
      </div>

      {#if loading}
        <p class='workspace-empty' role='status'>Loading entries...</p>
      {:else if !entries.length}
        <div class='workspace-empty'>
          <h3>No entries yet</h3>
          <p class='description'>Create or import an entry to get started.</p>
        </div>
      {:else if !visibleEntries.length}
        <div class='workspace-empty'>
          <h3>No matching entries</h3>
          <p class='description'>Try another search or filter.</p>
          <button type='button' class='btn btn-secondary' onclick={() => { entrySearch = ''; setEntryFilter('all'); clearEntrySelection(); }}>Clear filters</button>
        </div>
      {:else}
        <div class='workspace-list-heading' class:has-selection={selectedVisibleEntries.length > 0}>
          <label class='workspace-check checkbox-row' title='Select all matching entries'>
            <input type='checkbox' aria-label='Select all matching entries' checked={allVisibleSelected}
              indeterminate={selectedVisibleEntries.length > 0 && !allVisibleSelected} onchange={toggleVisibleSelection} />
            <span class='checkbox-box' aria-hidden='true'></span>
          </label>
          {#if selectedVisibleEntries.length || selectionMode}
            <span class='workspace-count' aria-live='polite'>{selectedVisibleEntries.length} selected</span>
            <button type='button' class='btn btn-quiet workspace-clear' onclick={clearEntrySelection}>Clear</button>
            <button type='button' class='btn btn-danger workspace-delete' disabled={!selectedVisibleEntries.length || deletingEntry}
              onclick={() => requestDeleteEntries(selectedVisibleEntries)}>
              <svg aria-hidden='true' width='17' height='17' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><path d='M3 6h18M8 6V3h8v3M5 6l1 15h12l1-15M10 10v7M14 10v7'/></svg>
              Delete selected
            </button>
          {:else}
            <span class='workspace-count'>{visibleEntries.length} {visibleEntries.length === 1 ? 'entry' : 'entries'}</span>
            <span class='workspace-date-heading'>Last edited</span>
          {/if}
        </div>
        <ul class='workspace-rows'>
          {#each visibleEntries as e (e.id)}
            <li class='workspace-row' class:selected={selectedEntryIds.includes(e.id)}>
              <label class='workspace-check checkbox-row'>
                <input type='checkbox' aria-label={`Select ${e.title || 'Untitled entry'}`} checked={selectedEntryIds.includes(e.id)} onchange={() => toggleEntrySelection(e.id)} />
                <span class='checkbox-box' aria-hidden='true'></span>
              </label>
              <button type='button' class='workspace-entry' aria-pressed={selectionMode || selectedEntryIds.length ? selectedEntryIds.includes(e.id) : undefined} disabled={!preferencesReady && !selectionMode && !selectedEntryIds.length}
                onclick={() => { if (selectionMode || selectedEntryIds.length) toggleEntrySelection(e.id); else void openEntry(e.id); }}>
                <span class='workspace-type' aria-hidden='true'><EntityTypeIcon type={e.remoteType} /></span>
                <span class='workspace-entry-details'>
                  <span class='workspace-entry-title'>{e.title || 'Untitled entry'}</span>
                  <EntityCategoryStatus remoteDetails={e.remoteDetails} />
                </span>
                <span class='workspace-entry-date' title={`Last edited ${new Date(e.modifiedAt).toLocaleString()}`}>{toRelativeTime(e.modifiedAt)}</span>
                <svg class='workspace-chevron' aria-hidden='true' width='16' height='16' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><path d='m9 18 6-6-6-6'/></svg>
              </button>
            </li>
          {/each}
        </ul>
      {/if}
    </section>
    <!-- PROFILE SETTINGS -->
  {:else if view === 'profile'}
    <ProfileSettings
      {profileUuid}
      {preferredEditor}
      onBack={closeProfileSettings}
      onSaved={(editor) => { preferredEditor = editor; }}
    />
    <!-- VIEW EDITOR MODE -->
  {:else if view === 'editor'}
    <div inert={entriesToDelete.length > 0}>
      <div class='panel entry-editor-toolbar flex justify-between mb-2'>
          <button class='btn btn-secondary' type='button' onclick={openIndex} aria-label='Back' title='Back'><span aria-hidden='true'>←</span><span class='editor-action-label'>Back</span></button>
          <div class='entry-editor-actions flex gap-1'>
              {#if remoteLinks.length > 0}
                <div class='entry-editor-remote-actions flex gap-1'>
                  <button
                    type='button'
                    class='btn btn-secondary btn-external-link'
                    aria-label='Open in eLabFTW'
                    title={remoteLinks.length === 1
                      ? `Open ${remoteLinks[0].type} #${remoteLinks[0].remoteId} on ${remoteLinks[0].siteUrl}`
                      : 'Choose an eLabFTW instance'}
                    onclick={() => openRemoteModal('open')}
                  >
                    <svg aria-hidden='true' width='1em' height='1em' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'><path d='M14 3h7v7M10 14 21 3M21 13v7a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1h7'/></svg>
                    <span class='editor-action-label'>Open in eLabFTW</span>
                  </button>
                  <button type='button' class='btn btn-secondary' onclick={() => openRemoteModal('pull')} aria-label='Pull' title='Pull'>
                    <svg aria-hidden='true' width='1em' height='1em' viewBox='0 0 384 512'><path fill='currentColor' d='M169.4 502.6c12.5 12.5 32.8 12.5 45.3 0l160-160c12.5-12.5 12.5-32.8 0-45.3s-32.8-12.5-45.3 0L224 402.7V32c0-17.7-14.3-32-32-32s-32 14.3-32 32v370.7L54.6 297.3c-12.5-12.5-32.8-12.5-45.3 0s-12.5 32.8 0 45.3l160 160z'/></svg>
                    <span class='editor-action-label'>Pull</span>
                  </button>
                  <button type='button' class='btn btn-secondary btn-quiet'
                          aria-label='Unlink'
                          title='Remove the local sync link without deleting either entry'
                          onclick={() => openRemoteModal('unlink')}>
                    <svg aria-hidden='true' width='1em' height='1em' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'><path d='m18.84 12.25 1.72-1.71a4 4 0 0 0-5.66-5.66l-1.72 1.71M5.16 11.75l-1.72 1.71a4 4 0 0 0 5.66 5.66l1.72-1.71M8 2v4M2 8h4m10 14v-4m6-2h-4'/></svg>
                    <span class='editor-action-label'>Unlink</span>
                  </button>
                </div>
              {/if}
            <button class='btn btn-secondary' type='button' disabled={!currentEntryId}
                    aria-label='Push' title='Push' onclick={() => openPushModal('single', currentEntryId)}>
              <svg aria-hidden='true' width='1em' height='1em' viewBox='0 0 384 512'><path fill='currentColor' d='M214.6 9.4c-12.5-12.5-32.8-12.5-45.3 0l-160 160c-12.5 12.5-12.5 32.8 0 45.3s32.8 12.5 45.3 0L160 109.3V480c0 17.7 14.3 32 32 32s32-14.3 32-32V109.3l105.4 105.4c12.5 12.5 32.8 12.5 45.3 0s12.5-32.8 0-45.3l-160-160z'/></svg>
              <span class='editor-action-label'>Push</span>
            </button>
            <button class='btn btn-quiet workspace-editor-delete' type='button' aria-label='Delete local entry' title='Delete local entry'
              disabled={currentEntryId === null || savingEntry || remoteActionInProgress}
              onclick={() => { if (currentEntryId !== null) requestDeleteEntries([{id: currentEntryId, title: entryTitle}], true); }}>
              <svg aria-hidden='true' width='18' height='18' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><path d='M3 6h18M8 6V3h8v3M5 6l1 15h12l1-15M10 10v7M14 10v7'/></svg>
            </button>
            <button class='btn btn-primary' type='submit' form='entry-editor-form' disabled={savingEntry} aria-label='Save' title='Save'>
              <svg aria-hidden='true' width='1em' height='1em' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><path d='M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11l5 5v11a2 2 0 0 1-2 2z'/><path d='M17 21v-8H7v8M7 3v5h8'/></svg>
              <span class='editor-action-label'>Save</span>
            </button>
          </div>
      </div>
      <div class='editor-layout'>
        <form id='entry-editor-form' class='panel' onsubmit={handleSubmit}>
        <div>
          <label for='entryTitle'>Title</label>
          <input
            {@attach autofocus}
            required
            id='entryTitle'
            type='text'
            class='input text-strong text-big'
            bind:value={entryTitle}
            placeholder='Title of your entry'
          />
        </div>

        <div class='mt-2 mb-1'>
          <span id='entryMainTextLabel' class='text-strong'>Content</span>
        </div>
        {#if entryContentType === 1}
          <TinyMceEditor
            value={entryMainText}
            onChange={(next) => { entryMainText = next; }}
            label='entryMainTextLabel'
          />
        {:else}
          <MarkdownEditor
            value={entryMainText}
            onChange={(next) => { entryMainText = next; }}
            label='entryMainTextLabel'
          />
        {/if}
        </form>
        <aside class='editor-sidebar'>
          <details class='panel entry-info-accordion' bind:open={entryInfoExpanded}>
            <summary class='entry-panel-heading'>
              <h3>Entry information</h3>
              <svg class='entry-chevron' aria-hidden='true' width='16' height='16' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><path d='m6 9 6 6 6-6'/></svg>
            </summary>
            <div class='entry-detail-content'>
            <div class='entry-info-row'><span>Type</span><span class='flex items-center gap-03'><EntityTypeIcon type={linkedEntityType} /> {linkedEntityType === 'resource' ? 'Resource' : linkedEntityType === 'experiment' ? 'Experiment' : 'Local entry'}</span></div>
            <div class='entry-info-row'><span>Category / Status</span><EntityCategoryStatus remoteDetails={selectedEntry?.remoteDetails} emptyLabel={remoteLinks.length > 0 ? 'Pull to load' : 'Not linked'} /></div>
            <div class='entry-info-row'><span>Created</span><span>{selectedEntry ? new Intl.DateTimeFormat(undefined, {dateStyle: 'medium', timeStyle: 'short'}).format(new Date(selectedEntry.createdAt)) : 'Not saved yet'}</span></div>
            <div class='entry-info-row'><span>Modified</span><span>{selectedEntry ? new Intl.DateTimeFormat(undefined, {dateStyle: 'medium', timeStyle: 'short'}).format(new Date(selectedEntry.modifiedAt)) : 'Not saved yet'}</span></div>
            <div class='entry-info-row'><span>Content type</span><span>{entryContentType === 1 ? 'HTML (TinyMCE)' : 'Markdown'}</span></div>
            {#if selectedEntry?.remoteDetails && selectedEntry.remoteSource}
              <p class='description mt-1 entry-pull-source'>Last pulled from {selectedEntry.remoteSource}</p>
            {/if}
            </div>
          </details>
          {#key uploadsRefreshKey}
            <UploadsPanel
              {profileUuid}
              entryId={currentEntryId}
              {ensureEntrySaved}
              compact
            />
          {/key}
          <EntryReadonlyPanels
            remoteDetails={selectedEntry?.remoteDetails}
            linked={remoteLinks.length > 0}
          />
        </aside>
      </div>
    </div>
  {/if}
  {#if importModalOpen}
    <EntryImportModal
      {profileUuid}
      onClose={() => { importModalOpen = false; }}
      onImport={confirmImport}
    />
  {/if}
  {#if pushModalOpen}
    <InstancesPushModal
      {profileUuid}
      force={lastFailedPush !== null}
      lockedEntityType={pushMode === 'single' ? linkedEntityType : null}
      onClose={closePushModal}
      onPush={confirmPush}
    />
  {/if}
  {#if remoteModalMode}
    <EntryRemoteModal
      links={remoteLinks}
      mode={remoteModalMode}
      onClose={closeRemoteModal}
      onOpen={(link) => {
        openExternalURL(link.url);
        closeRemoteModal();
      }}
      onPull={confirmPull}
      onUnlink={confirmUnlink}
    />
  {/if}
  {#if pendingLeave}
    <Modal title='Unsaved changes' onClose={() => pendingLeave = null}>
      <p>This entry has unsaved local changes. You can keep editing, discard them, or save before leaving.</p>
      {#snippet actions()}
        <div class='unsaved-leave-actions'>
          <button type='button' class='btn btn-secondary' disabled={savingEntry} onclick={() => pendingLeave = null}>Keep editing</button>
          <button type='button' class='btn btn-danger' disabled={savingEntry} onclick={discardAndLeave}>Discard changes</button>
          <button type='button' class='btn btn-primary' disabled={savingEntry || !entryTitle.trim()} onclick={saveAndLeave}>
            {savingEntry ? 'Saving...' : 'Save and leave'}
          </button>
        </div>
      {/snippet}
    </Modal>
  {/if}
  {#if entriesToDelete.length}
    <Modal title={entriesToDelete.length === 1 ? 'Delete entry' : `Delete ${entriesToDelete.length} entries`} onClose={cancelDeleteEntries}>
      {#if entriesToDelete.length === 1}
        <p>Delete "{entriesToDelete[0].title || 'Untitled entry'}" from this device?</p>
      {:else}
        <p>Delete the {entriesToDelete.length} selected entries from this device?</p>
      {/if}
      <p class='description'>Local entries and their local data will be removed. Remote entries in eLabFTW are not deleted. This cannot be undone.</p>
      {#if deleteFromEditor && hasUnsavedChanges}
        <p>Unsaved changes to this entry will also be lost.</p>
      {/if}
      {#snippet actions()}
        <button class='btn btn-secondary' type='button' disabled={deletingEntry} onclick={cancelDeleteEntries}>Cancel</button>
        <button class='btn btn-danger' type='button' disabled={deletingEntry} onclick={confirmDeleteEntries}>
          {deletingEntry ? 'Deleting...' : entriesToDelete.length === 1 ? 'Delete entry' : `Delete ${entriesToDelete.length} entries`}
        </button>
      {/snippet}
    </Modal>
  {/if}
</div>
