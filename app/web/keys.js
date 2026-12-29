// Key combinations, written like ctrl+shift+t.

export const mac = window.shell ? window.shell.platform === 'macos' : /Mac/.test(navigator.platform);

import { baseKey } from './pane/pane.js';

const order = ['ctrl', 'cmd', 'win', 'alt', 'shift'];

function held(e) {
  return [e.ctrlKey && 'ctrl', e.metaKey && (mac ? 'cmd' : 'win'), e.altKey && 'alt', e.shiftKey && 'shift'].filter(Boolean);
}

const name = key => key === ' ' ? 'space' : key.toLowerCase();

// chords returns all ways to write what an event has pressed.
function chords(e) {
  const mods = held(e), list = [];
  // AltGr types characters, though Windows tells it as Ctrl and Alt.
  if (e.getModifierState?.('AltGraph') && e.key.length === 1) return list;
  const base = baseKey(e);
  if (base) list.push([...mods, name(base)]);
  list.push([...mods, name(e.key)]);
  if (e.shiftKey && e.key.length === 1 && e.key.toLowerCase() === e.key.toUpperCase()) {
    list.push([...mods.filter(m => m !== 'shift'), name(e.key)]); // ctrl++ needs shift on many keyboards
  }
  return list.map(c => c.join('+'));
}

export function normal(chord) {
  const parts = chord.toLowerCase().split('+');
  let key = parts.pop();
  if (key === '') { key = '+'; parts.pop(); }
  return [...order.filter(m => parts.includes(m)), key].join('+');
}

const modifierKeys = ['Shift', 'Control', 'Alt', 'Meta', 'AltGraph', 'CapsLock', 'Dead', 'Process', 'Unidentified'];

// record returns the combination of an event for the settings, or nothing
// while only modifiers are down.
export function record(e) {
  if (modifierKeys.includes(e.key)) return '';
  const mods = held(e), base = baseKey(e);
  if (!mods.some(m => m !== 'shift') && e.key.length === 1) return ''; // someone may want to type it
  return [...mods, name(base || e.key)].join('+');
}

export class Keys {
  constructor(actions, bindings) {
    bindings ??= {};
    this.of = new Map();
    this.map = new Map();
    for (const a of actions) {
      const keys = (bindings[a.id] ?? a.keys ?? []).map(normal);
      this.of.set(a.id, keys);
      for (const k of keys) if (!this.map.has(k) || bindings[a.id]) this.map.set(k, a.id);
    }
  }

  find(e) {
    if (modifierKeys.includes(e.key)) return;
    for (const c of chords(e)) if (this.map.has(c)) return this.map.get(c);
  }
}

const symbols = {
  cmd: '⌘', ctrl: mac ? '⌃' : 'Ctrl', alt: mac ? '⌥' : 'Alt', shift: mac ? '⇧' : 'Shift', win: 'Win',
  arrowup: '↑', arrowdown: '↓', arrowleft: '←', arrowright: '→', enter: mac ? '↩' : 'Enter', tab: mac ? '⇥' : 'Tab',
  escape: 'Esc', backspace: mac ? '⌫' : 'Backspace', delete: mac ? '⌦' : 'Del', pageup: mac ? '⇞' : 'PgUp', pagedown: mac ? '⇟' : 'PgDn',
  home: mac ? '↖' : 'Home', end: mac ? '↘' : 'End', space: 'Space', insert: 'Ins',
};

// show returns the parts of a combination as they are on keyboards.
export function show(chord) {
  const parts = normal(chord).split('+');
  if (parts.at(-1) === '') parts.splice(-2, 2, '+');
  return parts.map(p => symbols[p] ?? (p.length === 1 ? p.toUpperCase() : p[0].toUpperCase() + p.slice(1)));
}

export function chord(text) {
  return show(text).map(p => Object.assign(document.createElement('kbd'), { textContent: p }));
}
