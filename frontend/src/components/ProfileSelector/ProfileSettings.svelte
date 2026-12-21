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
  import { GetAppVersion, SetPreferredEditor } from '../../../bindings/elabftw-lite/app';
  import { errorMessage, openPrivacyPolicy, preventDefaultSubmit } from '../../utils/helpers';
  import { showAlert } from '../stores/alert.svelte';
  import InstancesView from '../Instances/InstancesView.svelte';

  type PreferredEditor = 'tinymce' | 'markdown';
  type Props = {
    profileUuid: string;
    preferredEditor: PreferredEditor;
    onBack: () => void;
    onSaved: (editor: PreferredEditor) => void;
  };

  let {profileUuid, preferredEditor, onBack, onSaved}: Props = $props();
  let selectedEditor = $derived(preferredEditor);
  let saving = $state(false);
  let appVersion = $state('');

  onMount(() => {
    void GetAppVersion().then((version) => { appVersion = version; }).catch(() => { appVersion = 'unavailable'; });
  });

  async function savePreference(): Promise<void> {
    saving = true;
    try {
      await SetPreferredEditor(profileUuid, selectedEditor);
      onSaved(selectedEditor);
      showAlert({type: 'success', message: 'Editor preference saved ✔'});
    } catch (e: unknown) {
      showAlert({type: 'error', message: errorMessage(e)});
    } finally {
      saving = false;
    }
  }
</script>

<div class='profile-settings'>
  <button type='button' class='btn btn-quiet settings-return' onclick={onBack}>
    <span aria-hidden='true'>←</span> Back to workspace
  </button>
  <section class='settings-section' aria-labelledby='editor-preferences-heading'>
    <div class='settings-section-heading'>
      <h2 id='editor-preferences-heading'>Editor preferences</h2>
    </div>
    <form onsubmit={preventDefaultSubmit(savePreference)} class='settings-preference'>
      <div>
        <label for='preferredEditor'>Default editor for new entries</label>
        <p id='preferred-editor-help' class='description'>Existing entries keep their original editor.</p>
      </div>
      <div class='settings-preference-controls'>
        <select id='preferredEditor' class='input' bind:value={selectedEditor} aria-describedby='preferred-editor-help'>
          <option value='tinymce'>TinyMCE (rich text)</option>
          <option value='markdown'>Markdown</option>
        </select>
        <button type='submit' class='btn btn-primary' disabled={saving || selectedEditor === preferredEditor}>
          {saving ? 'Saving...' : 'Save preference'}
        </button>
      </div>
    </form>
  </section>
  <InstancesView {profileUuid} />
  <button type='button' class='link-button' onclick={openPrivacyPolicy}>Privacy Policy</button>
  {#if appVersion}
    <footer class='settings-version description'>eLabFTW lite · Version {appVersion}</footer>
  {/if}
</div>
