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
  import { GetAppVersion, SetPreferredEditor, SetPreferredTheme } from '../../../bindings/elabftw-lite/app';
  import type { Theme } from '../../utils/theme';
  import { errorMessage, openPrivacyPolicy, preventDefaultSubmit } from '../../utils/helpers';
  import { showAlert } from '../stores/alert.svelte';
  import InstancesView from '../Instances/InstancesView.svelte';

  type PreferredEditor = 'tinymce' | 'markdown';
  type Props = {
    profileUuid: string;
    preferredEditor: PreferredEditor;
    preferredTheme: Theme;
    onThemeChanged: (theme: Theme) => void;
    onBack: () => void;
    onSaved: (editor: PreferredEditor) => void;
  };

  let {profileUuid, preferredEditor, preferredTheme, onThemeChanged, onBack, onSaved}: Props = $props();
  const themes: {value: Theme; label: string}[] = [
    {value: 'light', label: 'Light'},
    {value: 'dark', label: 'Dark'},
    {value: 'midnight', label: 'Midnight'},
  ];
  let savingTheme = $state(false);
  let selectedTheme = $derived(preferredTheme);
  let selectedEditor = $derived(preferredEditor);
  let saving = $state(false);
  let appVersion = $state('');

  onMount(() => {
    void GetAppVersion().then((version) => { appVersion = version; }).catch(() => { appVersion = 'unavailable'; });
  });

  async function changeTheme(theme: Theme): Promise<void> {
    if (savingTheme || theme === preferredTheme) return;
    savingTheme = true;
    try {
      await SetPreferredTheme(profileUuid, theme);
      onThemeChanged(theme);
    } catch (e: unknown) {
      selectedTheme = preferredTheme;
      showAlert({type: 'error', message: errorMessage(e)});
    } finally {
      savingTheme = false;
    }
  }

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
  <button type='button' class='btn btn-quiet settings-return' onclick={onBack} disabled={savingTheme}>
    <span aria-hidden='true'>←</span> Back to workspace
  </button>
  <section class='settings-section' aria-labelledby='appearance-heading'>
    <div class='settings-section-heading'>
      <h2 id='appearance-heading'>Appearance</h2>
    </div>
    <fieldset class='theme-picker' disabled={savingTheme} aria-describedby='theme-help'>
      <legend>Color theme</legend>
      <p id='theme-help' class='description'>Choose a theme for this profile. Light is the default.</p>
      <div class='theme-options'>
        {#each themes as theme (theme.value)}
          <label class='theme-option'>
            <span class='theme-preview' data-preview={theme.value} aria-hidden='true'>
              <span></span>
              <span></span>
            </span>
            <span class='theme-option-label'>
              <input type='radio' name='preferredTheme' value={theme.value}
                bind:group={selectedTheme}
                onchange={() => { void changeTheme(theme.value); }} />
              {theme.label}
            </span>
          </label>
        {/each}
      </div>
    </fieldset>
  </section>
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
