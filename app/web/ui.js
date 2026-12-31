// What shows above the panes: menus, dialogs, the palette and messages.
import { commandIcon } from './icons.js';
import { chord } from './keys.js';

// h makes an element.
export function h(tag, properties = {}, ...children) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(properties)) {
    if (v === undefined || v === null) continue;
    if (k.startsWith('on')) e.addEventListener(k.slice(2), v);
    else if (k === 'style') Object.assign(e.style, v);
    else if (k in e && !k.startsWith('aria')) e[k] = v;
    else e.setAttribute(k, v);
  }
  e.append(...children.flat().filter(c => c !== undefined && c !== null && c !== false));
  return e;
}

export async function api(method, path, body) {
  const response = await fetch('api/' + path, { method, body: body === undefined ? undefined : JSON.stringify(body) });
  if (response.status === 204) return;
  const value = await response.json();
  if (!response.ok) throw Object.assign(new Error(value.error ?? response.statusText), { status: response.status });
  return value;
}

// Native surfaces are above the page, so that the panes have to be drawn in
// the page while something covers them. covers counts what does.
let covers = 0;
let changed = () => {};
export function onCover(fn) { changed = fn; }
export const covered = () => covers > 0;

function cover() {
  covers++;
  changed();
  let done = false;
  return () => {
    if (done) return;
    done = true;
    covers--;
    changed();
  };
}

function layer(content, close, shade) {
  const uncover = cover();
  const root = h('div', { className: 'cover' + (shade ? ' shade' : ''), onmousedown: e => { if (e.target === root) { e.preventDefault(); end(); } } }, content);
  const end = result => { root.remove(); uncover(); close?.(result); };
  root.addEventListener('contextmenu', e => e.preventDefault());
  document.body.append(root);
  return end;
}

// menu shows items {title, command, icon, disabled, separator} and returns
// the command that the user picked. Items have the icon of their command by
// default.
export async function menu(items, { x, y, native }) {
  if (native) {
    const { command } = await api('POST', 'menu', items.map(({ title, command, disabled, separator }) => ({ title, command, disabled, separator })));
    return command;
  }
  return new Promise(resolve => {
    const list = h('div', { className: 'menu', role: 'menu' });
    const end = layer(list, resolve);
    for (const i of items) {
      list.append(i.separator ? h('hr') : h('button', { role: 'menuitem', disabled: i.disabled, onclick: () => end(i.command) }, i.icon ?? commandIcon(i.command), i.title));
    }
    list.addEventListener('keydown', e => {
      const all = [...list.querySelectorAll('button:enabled')], at = all.indexOf(document.activeElement);
      if (e.key === 'Escape') end();
      else if (e.key === 'ArrowDown') all[(at + 1) % all.length].focus();
      else if (e.key === 'ArrowUp') all.at(at <= 0 ? -1 : at - 1).focus();
      else return;
      e.preventDefault();
      e.stopPropagation();
    });
    list.style.left = Math.max(4, Math.min(x, innerWidth - list.offsetWidth - 4)) + 'px';
    list.style.top = Math.max(4, Math.min(y, innerHeight - list.offsetHeight - 4)) + 'px';
    list.tabIndex = -1;
    list.focus();
  });
}

// ask shows a dialog and returns the value of the button that was used.
export function ask({ title, text, code, body, buttons }) {
  return new Promise(resolve => {
    const list = buttons.map(b => h('button', { className: 'button ' + (b.kind ?? ''), onclick: () => end(b.value) }, b.title));
    const box = h('div', { className: 'dialog', role: 'dialog', 'aria-label': title, onkeydown: e => {
      if (e.key === 'Escape') { e.preventDefault(); end(); }
      e.stopPropagation();
    } }, h('h2', {}, title), text && h('p', {}, text), code && h('pre', {}, code), body, h('div', { className: 'buttons' }, list));
    const end = layer(box, resolve, true);
    list.at(-1).focus();
  });
}

const toasts = document.getElementById('toasts');

export function toast(title, body = '', { error, click, time = 6000 } = {}) {
  const uncover = cover();
  const end = () => { box.remove(); uncover(); };
  const box = h('div', { className: 'toast' + (error ? ' error' : ''), onclick: () => { end(); click?.(); } }, title && h('b', {}, title), body);
  toasts.append(box);
  while (toasts.childElementCount > 4) toasts.firstChild.click?.call(toasts.firstChild);
  // It waits for someone to look.
  const wait = () => setTimeout(() => document.hasFocus() ? end() : window.addEventListener('focus', wait, { once: true }), time);
  wait();
}

// score rates how well a text has the letters of a query, in their order.
// It returns the places of the letters, or nothing without a match.
export function match(query, text) {
  const q = query.toLowerCase().replaceAll(' ', ''), t = text.toLowerCase();
  let best;
  for (let start = t.indexOf(q[0]); start >= 0; start = t.indexOf(q[0], start + 1)) {
    const at = [start];
    let score = start === 0 ? 8 : /[^\p{L}\d]/u.test(t[start - 1]) ? 6 : 0;
    for (let i = 1; i < q.length; i++) {
      const next = t.indexOf(q[i], at[i - 1] + 1);
      if (next < 0) return best;
      score += next === at[i - 1] + 1 ? 5 : /[^\p{L}\d]/u.test(t[next - 1]) ? 4 : -1;
      at.push(next);
    }
    if (!best || score > best.score) best = { score, at };
  }
  return best;
}

// pick shows the palette with items {name, icon, keys, value}.
export function pick(items, placeholder) {
  return new Promise(resolve => {
    const list = h('ul', { role: 'listbox' });
    const input = h('input', { type: 'text', placeholder, spellcheck: false, 'aria-label': placeholder });
    const box = h('div', { className: 'palette', role: 'dialog' }, input, list);
    let shown = [], at = 0;
    const select = i => {
      at = (i + shown.length) % (shown.length || 1);
      [...list.children].forEach((e, k) => e.setAttribute('aria-selected', k === at));
      list.children[at]?.scrollIntoView({ block: 'nearest' });
    };
    const show = () => {
      const query = input.value.trim();
      shown = items.map((item, i) => ({ item, i, m: query ? match(query, item.name) : { score: 0, at: [] } }))
        .filter(e => e.m).sort((a, b) => b.m.score - a.m.score || a.i - b.i);
      list.replaceChildren(...shown.map(({ item, m }, i) => h('li', {
        role: 'option', onmousemove: () => { if (at !== i) select(i); }, onclick: () => end(item.value),
      }, item.icon, h('span', { className: 'name' }, [...item.name].map((c, k) => m.at.includes(k) ? h('b', {}, c) : c)), item.keys && h('span', {}, chord(item.keys)))));
      if (!shown.length) list.append(h('div', { className: 'none' }, 'Nothing found'));
      select(0);
    };
    input.addEventListener('input', show);
    box.addEventListener('keydown', e => {
      e.stopPropagation();
      if (e.key === 'Escape') end();
      else if (e.key === 'ArrowDown' || e.key === 'Tab' && !e.shiftKey) select(at + 1);
      else if (e.key === 'ArrowUp' || e.key === 'Tab') select(at - 1);
      else if (e.key === 'Enter' && !e.isComposing) { if (shown[at]) end(shown[at].item.value); }
      else return;
      e.preventDefault();
    });
    const end = layer(box, resolve);
    show();
    input.focus();
  });
}
