<script lang="ts">
  import { onMount } from 'svelte';
  import EasyMDE from 'easymde';
  import { requestMobileInputVisibility } from '../utils/mobileKeyboard';
  import 'easymde/dist/easymde.min.css';

  type Props = {
    value: string;
    onChange?: (value: string) => void;
    label: string;
  };

  let { value, onChange, label }: Props = $props();

  let textarea: HTMLTextAreaElement;
  let editor: EasyMDE;

  onMount(() => {
    editor = new EasyMDE({
      element: textarea,
      spellChecker: false,
      autofocus: false,
      status: false,
    });

    editor.value(value);

    editor.codemirror.on('focus', requestMobileInputVisibility);
    editor.codemirror.on('cursorActivity', requestMobileInputVisibility);
    editor.codemirror.on('change', () => {
      const next = editor.value();
      onChange?.(next);
    });

    return () => {
      editor.codemirror.off('focus', requestMobileInputVisibility);
      editor.codemirror.off('cursorActivity', requestMobileInputVisibility);
      editor.toTextArea();
    };
  });

  $effect(() => {
    if (editor && editor.value() !== value) {
      editor.value(value);
    }
  });
</script>

<textarea aria-labelledby={label} bind:this={textarea}></textarea>
