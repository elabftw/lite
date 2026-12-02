// Shared keyboard handling for native mobile WebViews and touch browsers.
const revealEvent = 'elabftw:reveal-focused-input';
const margin = 12;

export function requestMobileInputVisibility(): void {
  window.dispatchEvent(new Event(revealEvent));
}

function activeInput(): HTMLElement | null {
  const element = document.activeElement;
  if (!(element instanceof HTMLElement)) return null;
  if (element instanceof HTMLInputElement) {
    if (element.disabled || element.readOnly || !['text', 'search', 'password', 'url', 'email', 'tel', 'number'].includes(element.type)) return null;
    return element;
  }
  if (element instanceof HTMLTextAreaElement) return element.disabled || element.readOnly ? null : element;
  if (element.isContentEditable || element.matches('.tox-edit-area__iframe')) return element;
  return null;
}

type VerticalRect = {top: number; bottom: number};

function selectionRect(doc: Document): DOMRect | null {
  const selection = doc.getSelection();
  if (!selection?.rangeCount || !selection.focusNode) return null;
  const range = doc.createRange();
  range.setStart(selection.focusNode, selection.focusOffset);
  range.collapse(true);
  const rect = range.getBoundingClientRect();
  return rect.height ? rect : null;
}

function focusedRect(element: HTMLElement): VerticalRect {
  // CodeMirror uses a small, sometimes off-screen textarea for input. Follow the rendered cursor.
  const cursor = element.closest('.CodeMirror')?.querySelector('.CodeMirror-cursor');
  if (cursor) {
    const rect = cursor.getBoundingClientRect();
    if (rect.height) return rect;
  }
  const rect = element.getBoundingClientRect();
  if (element instanceof HTMLIFrameElement && element.contentDocument) {
    // TinyMCE's selection coordinates are relative to its iframe viewport.
    const caret = selectionRect(element.contentDocument);
    if (caret) {
      const top = rect.top + element.clientTop;
      return {
        top: top + Math.max(0, Math.min(element.clientHeight, caret.top)),
        bottom: top + Math.max(0, Math.min(element.clientHeight, caret.bottom)),
      };
    }
  } else if (element.isContentEditable) {
    const caret = selectionRect(document);
    if (caret) return caret;
  }
  return rect;
}

// Oversized fields should keep their beginning visible instead of oscillating
// between their top and bottom on every input event.
export function visibilityDelta(rect: VerticalRect, top: number, bottom: number): number {
  if (bottom <= top) return 0;
  if (rect.bottom - rect.top > bottom - top) {
    return rect.top < top || rect.top > bottom ? rect.top - top : 0;
  }
  if (rect.top < top) return rect.top - top;
  if (rect.bottom > bottom) return rect.bottom - bottom;
  return 0;
}

function revealInput(element: HTMLElement, top: number, bottom: number): void {
  // Reveal within scrollable containers first (including app and TinyMCE dialogs).
  const scrollingElement = document.scrollingElement;
  for (let parent = element.parentElement; parent && parent !== document.body && parent !== scrollingElement; parent = parent.parentElement) {
    if (parent.scrollHeight <= parent.clientHeight || !/auto|scroll|overlay/.test(getComputedStyle(parent).overflowY)) continue;
    const bounds = parent.getBoundingClientRect();
    const start = Math.max(top, bounds.top + parent.clientTop + margin);
    const end = Math.min(bottom, bounds.top + parent.clientTop + parent.clientHeight - margin);
    const delta = visibilityDelta(focusedRect(element), start, end);
    if (Math.abs(delta) > 1) parent.scrollTop += delta;
  }
  // Fixed dialogs have their own scrollports. Never scroll the page behind them.
  if (element.closest('.modal-backdrop, .tox-dialog-wrap')) return;
  const delta = visibilityDelta(focusedRect(element), top, bottom);
  if (Math.abs(delta) > 1) window.scrollBy({top: delta, behavior: 'instant'});
}

export function installMobileKeyboard(): () => void {
  const root = document.documentElement;
  const viewport = window.visualViewport;
  const touchDevice = window.matchMedia('(pointer: coarse), (hover: none)');
  let fullHeight = 0;
  let layoutWidth = 0;
  let keyboardOpen = false;
  let animationFrame = 0;
  let settleTimer = 0;

  function updateViewport(): void {
    const height = viewport?.height ?? window.innerHeight;
    const top = viewport?.offsetTop ?? 0;
    // Ignore height changes caused only by pinch zoom. Use layout width to detect rotation.
    const unscaledHeight = height * (viewport?.scale ?? 1);
    if (Math.abs(root.clientWidth - layoutWidth) > 80) {
      layoutWidth = root.clientWidth;
      fullHeight = unscaledHeight;
    }
    fullHeight = Math.max(fullHeight, unscaledHeight);
    // Keep the keyboard state during transitions between two fields, but clear it
    // as soon as the viewport recovers (even if TinyMCE retains its focus).
    keyboardOpen = touchDevice.matches && navigator.maxTouchPoints > 0 &&
      (keyboardOpen || activeInput() !== null) && fullHeight - unscaledHeight > 100;
    root.classList.toggle('mobile-keyboard-open', keyboardOpen);
    if (keyboardOpen) {
      root.style.setProperty('--mobile-visible-height', `${height}px`);
      root.style.setProperty('--mobile-visible-top', `${top}px`);
      // Android adjustResize already shrinks the layout viewport. Only add the
      // missing scroll room when the visual viewport is smaller (e.g. iOS).
      root.style.setProperty('--mobile-keyboard-inset', `${Math.max(0, root.clientHeight - top - height)}px`);
    } else {
      root.style.removeProperty('--mobile-visible-height');
      root.style.removeProperty('--mobile-visible-top');
      root.style.removeProperty('--mobile-keyboard-inset');
    }
  }

  function scheduleReveal(): void {
    if (!touchDevice.matches || !navigator.maxTouchPoints || animationFrame) return;
    animationFrame = window.requestAnimationFrame(() => {
      animationFrame = 0;
      updateViewport();
      const element = activeInput();
      if (!keyboardOpen || !element) return;
      const top = viewport?.offsetTop ?? 0;
      revealInput(element, top + margin, top + (viewport?.height ?? window.innerHeight) - margin);
    });
  }

  function onFocusOrResize(): void {
    scheduleReveal();
    // WebViews may animate the keyboard after focus or report intermediate sizes.
    window.clearTimeout(settleTimer);
    settleTimer = window.setTimeout(scheduleReveal, 300);
  }

  updateViewport();
  window.addEventListener('resize', onFocusOrResize);
  viewport?.addEventListener('resize', onFocusOrResize);
  // Update dialog geometry while panning, but do not fight manual scrolling.
  viewport?.addEventListener('scroll', updateViewport);
  document.addEventListener('focusin', onFocusOrResize);
  document.addEventListener('focusout', onFocusOrResize);
  document.addEventListener('input', scheduleReveal);
  window.addEventListener(revealEvent, scheduleReveal);

  return () => {
    window.removeEventListener('resize', onFocusOrResize);
    viewport?.removeEventListener('resize', onFocusOrResize);
    viewport?.removeEventListener('scroll', updateViewport);
    document.removeEventListener('focusin', onFocusOrResize);
    document.removeEventListener('focusout', onFocusOrResize);
    document.removeEventListener('input', scheduleReveal);
    window.removeEventListener(revealEvent, scheduleReveal);
    window.cancelAnimationFrame(animationFrame);
    window.clearTimeout(settleTimer);
    root.classList.remove('mobile-keyboard-open');
    root.style.removeProperty('--mobile-visible-height');
    root.style.removeProperty('--mobile-visible-top');
    root.style.removeProperty('--mobile-keyboard-inset');
  };
}
