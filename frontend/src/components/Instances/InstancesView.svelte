<!--
This file is part of eLabFTW lite.

@author Nicolas CARPi / Deltablot
@author Moustapha Camara / Deltablot
@copyright 2026 Deltablot
@see https://www.elabftw.net Official website
SPDX-License-Identifier: GPL-3.0-or-later
-->

<!--
This file contains the list of instances. It allows you to see instances,
log new instances, edit existing and delete. You can test the API as well
(info endpoint).
-->
<script lang='ts'>
  import { tick } from 'svelte';
  import {
    ListElabftwInstances,
    AddElabftwInstance,
    UpdateElabftwInstance,
    DeleteElabftwInstance,
    FetchElabftwInfo,
  } from '../../../bindings/elabftw-lite/app';
  import PasswordInput from '../PasswordInput.svelte';

  import type * as main from '../../../bindings/elabftw-lite/models';
  import { errorMessage, preventDefaultSubmit, openExternalURL } from '../../utils/helpers';
  import { showAlert } from "../stores/alert.svelte";
  type Props = {
    profileUuid: string;
    startWithAddForm?: boolean;
  };

  let {profileUuid, startWithAddForm = false}: Props = $props();
  let firstLoad = true;

  let loading = $state(false);
  let instances = $state<main.ElabftwInstance[]>([]);
  let instanceSiteUrl = $state('');
  let instanceApiKey = $state('');
  let instanceVerifyTls = $state(true);
  let editingInstanceId = $state<number | null>(null);

  let formOpen = $state(false);
  let instanceForm: HTMLFormElement | undefined = $state();
  let addInstanceButton: HTMLButtonElement | undefined = $state();
  const editButtons = $state<Record<number, HTMLButtonElement | undefined>>({});
  let saving = $state(false);

  async function restoreFormFocus(instanceId: number | null): Promise<void> {
    await tick();
    if (formOpen || saving) return;
    const editButton = instanceId === null ? undefined : editButtons[instanceId];
    // The original Edit button may no longer exist after refreshing the list.
    const target = editButton && !editButton.disabled ? editButton : addInstanceButton;
    target?.focus();
  }

  async function revealForm(): Promise<void> {
    formOpen = true;
    await tick();
    instanceForm?.focus({preventScroll: true});
    instanceForm?.scrollIntoView({block: 'nearest'});
  }

  function addInstance(): void {
    resetForm();
    showAlert(null);
    void revealForm();
  }

  async function refreshInstances(): Promise<void> {
    loading = true;
    try {
      instances = await ListElabftwInstances(profileUuid);
      if (firstLoad) {
        firstLoad = false;
        if (startWithAddForm && instances.length === 0 && !formOpen) addInstance();
      }
    } catch (e: unknown) {
      showAlert({type: 'error', message: errorMessage(e)});
    } finally {
      loading = false;
    }
  }

  // save or update an instance
  async function saveInstance(): Promise<void> {
    if (saving) return;
    const instanceId = editingInstanceId;
    saving = true;
    showAlert({
      type: 'info',
      message: editingInstanceId ? 'Updating instance...' : 'Adding instance...',
    });

    try {
      if (editingInstanceId) {
        await UpdateElabftwInstance(profileUuid, editingInstanceId, instanceSiteUrl, instanceApiKey, instanceVerifyTls);
        showAlert({type: 'success', message: 'eLabFTW instance updated ✔'});
      } else {
        await AddElabftwInstance(profileUuid, instanceSiteUrl, instanceApiKey, instanceVerifyTls);
        showAlert({type: 'success', message: 'eLabFTW instance added ✔'});
      }

      resetForm();
      await refreshInstances();
    } catch (e: unknown) {
      showAlert({type: 'error', message: errorMessage(e)});
    } finally {
      saving = false;
      if (!formOpen) await restoreFormFocus(instanceId);
    }
  }

  async function deleteInstance(id: number, siteUrl: string): Promise<void> {
    if (saving) return;
    const confirmed = window.confirm(`Delete eLabFTW instance "${siteUrl}"?`);
    if (!confirmed) return;
    saving = true;
    try {
      await DeleteElabftwInstance(profileUuid, id);
      resetForm();
      await refreshInstances();
    } catch (e: unknown) {
      showAlert({type: 'error', message: errorMessage(e)});
    } finally {
      saving = false;
      if (!formOpen) await restoreFormFocus(null);
    }
  }

  /* send a GET request to info endpoint and ensure the connection is ok */
  async function testInstance(id: number): Promise<void> {
    showAlert({type: 'info', message: 'Testing connection...'});
    try {
      const info = await FetchElabftwInfo(profileUuid, id);
      const version = info.raw?.elabftw_version;
      showAlert({
        type: 'success',
        message: version
          ? `Connected to eLabFTW ${version} ✔`
          : 'Connected to eLabFTW ✔',
      });
    } catch (e: unknown) {
      showAlert({type: 'error', message: errorMessage(e)});
    }
  }

  /* switch the view to edit mode for an instance */
  function editInstance(instance: main.ElabftwInstance): void {
    editingInstanceId = instance.id;
    instanceSiteUrl = instance.siteUrl;
    instanceApiKey = '';
    instanceVerifyTls = instance.verifyTls;
    showAlert(null);
    void revealForm();
  }

  function cancelEditInstance(): void {
    const instanceId = editingInstanceId;
    resetForm();
    showAlert(null);
    void restoreFormFocus(instanceId);
  }

  function resetForm(): void {
    formOpen = false;
    editingInstanceId = null;
    instanceSiteUrl = '';
    instanceApiKey = '';
    instanceVerifyTls = true;
  }

  const handleInstanceSubmit = preventDefaultSubmit(saveInstance);

  $effect(() => void refreshInstances());
</script>

<section class='settings-section' aria-labelledby='instances-heading'>
  <div class='settings-section-heading'>
    <div>
      <h2 id='instances-heading'>eLabFTW instances</h2>
      <p class='description'>Connect to eLabFTW to import and push entries.</p>
    </div>
    {#if !formOpen}
      <button bind:this={addInstanceButton} class='btn btn-primary' type='button' disabled={saving} onclick={addInstance}>+ Add instance</button>
    {/if}
  </div>

  {#if formOpen}
    <form bind:this={instanceForm} tabindex='-1' aria-labelledby='instance-form-heading' onsubmit={handleInstanceSubmit} class='settings-instance-form grid gap-1'>
      <h3 id='instance-form-heading'>{editingInstanceId ? 'Edit instance' : 'Add instance'}</h3>
      <fieldset class='settings-instance-fields grid gap-1' disabled={saving}>
        <div>
          <label for='instanceSiteUrl'>Site URL</label>
          <input
            required
            id='instanceSiteUrl'
            type='url'
            class='input'
            bind:value={instanceSiteUrl}
            placeholder='https://elab.example.org'
          />
        </div>
        <div>
          <label for='instanceApiKey'>API key</label>
          <PasswordInput
            id='instanceApiKey'
            bind:value={instanceApiKey}
            required={!editingInstanceId}
            placeholder={editingInstanceId ? 'Leave empty to keep current API key' : 'Your eLabFTW API key'}
          />
          <p class='description'>
            {#if editingInstanceId}Leave the API key empty to keep the current key. {/if}
            <button type='button' class='link-button' onclick={() => openExternalURL('https://doc.elabftw.net/docs/usage/api')}>How to create an API key</button>
          </p>
        </div>
        {#if import.meta.env.MODE === 'development'}
          <label class='checkbox-row flex items-center gap-1'>
            <input type='checkbox' bind:checked={instanceVerifyTls} />
            <span class='checkbox-box' aria-hidden='true'></span>
            <span>Verify TLS certificates</span>
          </label>
        {:else}
          <p class='description'>HTTPS with a valid certificate is required.</p>
        {/if}
      </fieldset>
      <div class='settings-form-actions'>
        {#if editingInstanceId !== null}
          <button type='button' class='btn btn-quiet settings-delete' disabled={saving} onclick={() => { if (editingInstanceId !== null) void deleteInstance(editingInstanceId, instances.find(instance => instance.id === editingInstanceId)?.siteUrl ?? instanceSiteUrl); }}>Delete instance</button>
        {/if}
        <div class='settings-save-actions'>
          <button class='btn btn-secondary' type='button' disabled={saving} onclick={cancelEditInstance}>Cancel</button>
          <button class='btn btn-primary' type='submit' disabled={saving}>
            {saving ? 'Saving...' : editingInstanceId ? 'Update instance' : 'Add instance'}
          </button>
        </div>
      </div>
    </form>
  {/if}

  {#if loading}
    <p class='description' role='status'>Loading instances...</p>
  {:else if instances.length === 0}
    {#if !formOpen}
      <p class='description'>No instances connected yet.</p>
    {/if}
  {:else}
    <ul class='settings-instance-list'>
      {#each instances as instance (instance.id)}
        <li class='settings-instance-row'>
          <div class='grid gap-03'>
            <span class='text-strong'>{instance.siteUrl}</span>
            {#if import.meta.env.MODE !== 'development' && !instance.siteUrl.toLowerCase().startsWith('https://')}
              <span class='text-orange'>Edit this instance to use HTTPS before connecting.</span>
            {:else}
              <span class={instance.verifyTls ? 'text-success' : 'text-orange'}>
                TLS verification: {instance.verifyTls ? 'enabled' : 'disabled'}
              </span>
            {/if}
          </div>
          <div class='settings-row-actions'>
            <button type='button' class='btn btn-secondary' aria-label={`Test connection to ${instance.siteUrl}`} disabled={formOpen || saving} onclick={() => testInstance(instance.id)}>Test connection</button>
            <button bind:this={editButtons[instance.id]} type='button' class='btn btn-secondary' aria-label={`Edit ${instance.siteUrl}`} disabled={formOpen || saving} onclick={() => editInstance(instance)}>Edit</button>
          </div>
        </li>
      {/each}
    </ul>
  {/if}
</section>
