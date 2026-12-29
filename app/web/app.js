import { Pane } from './pane/pane.js';
import { Keys, mac } from './keys.js';
import { api, ask, covered, h, menu, onCover, pick, toast } from './ui.js';
import { icon, profileIcon } from './icons.js';
import { openSettings } from './settings.js';

const windowID = new URLSearchParams(location.search).get('window') ?? '';
const here = '?window=' + encodeURIComponent(windowID);
const $ = id => document.getElementById(id);
const content = $('content'), strip = $('tabs');

let config;          // the settings, see App.settings
let keys;
let tabs = [];       // {id, title, color, root, focus, zoomed} or {id, settings}
let active;
let next = 1;
const panes = new Map(); // by their IDs: {id, tab, profile, view, state, order}
let clock = 0;

// The layout of a tab is a tree. Its leaves are {pane, profile, dir}, and
// its branches {split: 'row' or 'column', ratio, a, b}.
const leaves = n => !n ? [] : n.split ? [...leaves(n.a), ...leaves(n.b)] : [n];
const leafOf = (n, id) => leaves(n).find(l => l.pane === id);
const parentOf = (n, child) => !n?.split ? undefined : n.a === child || n.b === child ? n : parentOf(n.a, child) ?? parentOf(n.b, child);
function replace(tab, old, by) {
  const parent = parentOf(tab.root, old);
  if (!parent) tab.root = by;
  else if (parent.a === old) parent.a = by;
  else parent.b = by;
}

const profileOf = id => config.profiles.find(p => p.id === id) ?? config.profiles.find(p => p.id === config.settings.defaultProfile) ?? config.profiles[0];
const current = () => panes.get(active?.focus);

// Tabs.

function addTab(tab, at = tabs.length) {
  tab.id = next++;
  tab.view = h('div', { className: 'view', hidden: true });
  content.append(tab.view);
  tabs.splice(at, 0, tab);
  tab.element = h('div', { className: 'tab', role: 'tab', tabIndex: -1 });
  listenTab(tab);
  return tab;
}

function select(tab) {
  if (!tab) return;
  if (active !== tab) {
    active?.view.setAttribute('hidden', '');
    active = tab;
    tab.view.removeAttribute('hidden');
    tab.bell = false;
  }
  drawTabs();
  place();
  save();
  focus();
}

function focus() {
  if (covered() || document.querySelector('.tab [contenteditable]')) return;
  if (active?.settings) active.view.querySelector('.page')?.focus({ preventScroll: true });
  else current()?.view.focus();
}

function focusPane(id) {
  const p = panes.get(id);
  if (!p) return;
  p.order = ++clock;
  if (p.tab.focus !== id) {
    p.tab.focus = id;
    if (p.tab.zoomed) p.tab.zoomed = id;
    p.tab.bell = false;
    place();
    save();
  }
  drawTabs();
  if (p.tab === active) p.view.focus();
}

function titleOf(tab) {
  if (tab.settings) return 'Settings';
  if (tab.title) return tab.title;
  const p = panes.get(tab.focus), profile = profileOf(p?.profile);
  if (profile.suppressApplicationTitle) return profile.tabTitle || profile.name;
  return p?.state.title || profile.tabTitle || profile.name;
}

// shorten leaves out the start of a long path: its end tells more, but a tab
// cuts the end.
function shorten(title) {
  if (title.length <= 20 || !/^(~?[/\\]|[A-Za-z]:\\)/.test(title)) return title;
  const cuts = [...title.matchAll(/[/\\](?=.)/g)].map(m => m.index).filter(i => i > 0);
  const at = cuts.find(i => title.length - i < 20) ?? cuts.at(-1);
  return at ? '…' + title.slice(at) : title;
}

function drawTabs() {
  for (const tab of tabs) {
    const p = panes.get(tab.focus), profile = tab.settings ? undefined : profileOf(p?.profile);
    const title = titleOf(tab), color = tab.color ?? profile?.tabColor ?? '';
    // Of several panes, one with progress is enough to show it.
    const busy = leaves(tab.root).map(l => panes.get(l.pane)?.state).find(s => s?.bar);
    const key = JSON.stringify([title, color, profile?.icon, tab.settings, busy?.bar, busy?.progress, tab === active, tab.bell, tab.renaming]);
    if (tab.drawn === key || tab.renaming) continue;
    tab.drawn = key;
    const e = tab.element;
    e.classList.toggle('active', tab === active);
    e.classList.toggle('bell', !!tab.bell);
    e.setAttribute('aria-selected', tab === active);
    e.title = title;
    if (color) e.style.setProperty('--color', color);
    else e.style.removeProperty('--color');
    let mark = tab.settings ? icon('settings') : profileIcon(profile);
    if (busy) {
      mark = h('span', { className: `ring ${busy.bar}`, role: 'progressbar' });
      mark.style.setProperty('--percent', busy.progress);
    }
    e.replaceChildren(h('span', { className: 'mark' }, mark), h('span', { className: 'title' }, shorten(title)),
      h('button', { className: 'close', title: 'Close Tab', tabIndex: -1, onclick: ev => { ev.stopPropagation(); closeTab(tab); } }, icon('close')));
  }
  const list = tabs.map(t => t.element);
  if (list.length !== strip.children.length || list.some((e, i) => strip.children[i] !== e)) strip.replaceChildren(...list);
  document.title = active ? titleOf(active) : 'Terminal';
}

function listenTab(tab) {
  const e = tab.element;
  e.addEventListener('pointerdown', down => {
    if (down.target.closest('.close') || down.target.closest('[contenteditable]')) return;
    if (down.button === 1) return down.preventDefault();
    if (down.button !== 0) return;
    down.preventDefault();
    select(tab);
    let start = down.clientX, moving = false;
    const move = ev => {
      if (!moving && Math.abs(ev.clientX - start) < 5) return;
      if (!moving) e.setPointerCapture(down.pointerId);
      moving = true;
      e.classList.add('dragging');
      const at = tabs.indexOf(tab), left = tabs[at - 1]?.element, right = tabs[at + 1]?.element;
      const other = right && ev.clientX - start > right.offsetWidth / 2 + 2 ? at + 1 : left && start - ev.clientX > left.offsetWidth / 2 + 2 ? at - 1 : at;
      if (other !== at) {
        const before = e.offsetLeft;
        tabs.splice(at, 1);
        tabs.splice(other, 0, tab);
        drawTabs();
        e.setPointerCapture(down.pointerId); // moving it in the page lets it go
        start += e.offsetLeft - before;
      }
      e.style.translate = ev.clientX - start + 'px';
    };
    const up = () => {
      e.classList.remove('dragging');
      e.style.translate = '';
      window.removeEventListener('pointermove', move);
      window.removeEventListener('pointerup', up);
      window.removeEventListener('pointercancel', up);
      if (moving) save();
      focus();
    };
    window.addEventListener('pointermove', move);
    window.addEventListener('pointerup', up);
    window.addEventListener('pointercancel', up);
  });
  e.addEventListener('auxclick', ev => { if (ev.button === 1) closeTab(tab); });
  e.addEventListener('dblclick', () => { if (!tab.settings) rename(tab); });
  e.addEventListener('contextmenu', async ev => {
    ev.preventDefault();
    if (tab.renaming) return;
    const at = tabs.indexOf(tab);
    const command = await menu([
      ...tab.settings ? [] : [
        { title: 'Rename Tab', command: 'rename' }, { title: 'Tab Color…', command: 'color' },
        { title: 'Duplicate Tab', command: 'duplicate' },
        { title: 'Split Right', command: 'right' }, { title: 'Split Down', command: 'down' },
        ...config.native ? [{ title: 'Move to New Window', command: 'window', disabled: tabs.length < 2 }] : [],
        { separator: true },
      ],
      { title: 'Close Tab', command: 'close' },
      { title: 'Close Other Tabs', command: 'others', disabled: tabs.length < 2 },
      { title: 'Close Tabs to the Right', command: 'after', disabled: at === tabs.length - 1 },
    ], { x: ev.clientX, y: ev.clientY, native: config.native }).catch(() => {});
    switch (command) {
      case 'rename': return rename(tab);
      case 'color': return colorTab(tab);
      case 'duplicate': return newTab(sameAs(tab.focus), tab);
      case 'right': select(tab); return split('row');
      case 'down': select(tab); return split('column');
      case 'window': return detach(tab);
      case 'close': return closeTab(tab);
      case 'others': return closeTabs(tabs.filter(t => t !== tab));
      case 'after': return closeTabs(tabs.slice(tabs.indexOf(tab) + 1));
    }
    focus();
  });
}

function rename(tab) {
  if (!tab || tab.settings) return;
  const title = tab.element.querySelector('.title');
  const old = title.textContent = titleOf(tab);
  tab.renaming = true;
  title.contentEditable = 'plaintext-only';
  title.focus();
  getSelection().selectAllChildren(title);
  const end = keep => {
    if (!tab.renaming) return;
    tab.renaming = false;
    const text = title.textContent.trim();
    if (keep && text !== old) tab.title = text; // nothing brings the program's back
    title.removeAttribute('contenteditable');
    tab.drawn = undefined;
    drawTabs();
    save();
    focus();
  };
  title.addEventListener('blur', () => end(true));
  title.addEventListener('keydown', e => {
    e.stopPropagation();
    if (e.key === 'Enter' && !e.isComposing) { e.preventDefault(); end(true); }
    if (e.key === 'Escape') end(false);
  });
}

async function colorTab(tab) {
  let color;
  const swatches = ['#e5484d', '#f76b15', '#ffc53d', '#46a758', '#12a594', '#0090ff', '#6e56cf', '#e93d82'].map(c =>
    h('button', { className: 'tool', title: c, style: { background: c, borderRadius: '50%' }, onclick: e => { color = c; e.target.closest('.dialog').querySelector('.primary').click(); } }));
  const own = h('input', { type: 'color', title: 'Another color', value: tab.color ?? '#0090ff', onchange: () => { color = own.value; } });
  const answer = await ask({
    title: 'Tab Color', body: h('div', { style: { display: 'flex', gap: '8px', margin: '12px 0 20px', alignItems: 'center' } }, swatches, own),
    buttons: [{ title: 'No Color', value: 'none' }, { title: 'Done', value: 'ok', kind: 'primary' }],
  });
  if (answer === 'none') tab.color = undefined;
  else if (answer && color) tab.color = color;
  drawTabs();
  save();
  focus();
}

// What a new pane needs to be like another one.
const sameAs = id => { const p = panes.get(id); return p ? { profile: p.profile, from: id } : {}; };

async function start(request) {
  const from = panes.get(request.from) ?? current();
  const profile = profileOf(request.profile);
  if (!request.from && !request.dir && from && !profile.startingDirectory && from.profile === profile.id) request.from = from.id;
  try {
    const { pane, profile: used } = await api('POST', 'panes', { profile: profile.id, cols: from?.state.cols, rows: from?.state.rows, ...request });
    return { pane, profile: used };
  } catch (error) {
    toast(`${profile.name} did not start`, error.message, { error: true });
  }
}

async function newTab(request = {}, after) {
  const leaf = await start(request);
  if (!leaf) return;
  const at = after ? tabs.indexOf(after) + 1 : tabs.length;
  const tab = addTab({ root: leaf, focus: leaf.pane }, at);
  mount(tab);
  select(tab);
}

async function closeTabs(list, sure) {
  const ids = list.flatMap(t => leaves(t.root).map(l => l.pane));
  if (!sure && !await mayClose(ids, list.length > 1 ? `${list.length} tabs` : 'this tab')) return focus();
  for (const tab of list) {
    const at = tabs.indexOf(tab);
    if (at < 0) continue;
    for (const l of leaves(tab.root)) drop(l.pane);
    tab.close?.();
    tab.view.remove();
    tabs.splice(at, 1);
    if (active === tab) {
      active = undefined;
      if (tabs.length) select(tabs[Math.min(at, tabs.length - 1)]);
    }
  }
  drawTabs();
  save();
  if (!tabs.length) closeWindow(true);
}
const closeTab = (tab, sure) => closeTabs([tab], sure);

// mayClose asks if programs still run.
async function mayClose(ids, what) {
  const { confirmClose } = config.settings;
  if (confirmClose === 'never' || !ids.length) return true;
  const infos = await Promise.all(ids.map(id => api('GET', 'panes/' + id).catch(() => ({}))));
  const running = [...new Set(infos.filter(i => i.running && !i.exited).map(i => i.running))];
  if (confirmClose !== 'always' && !running.length) return true;
  return await ask({
    title: `Close ${what}?`, text: running.length ? `This ends ${running.slice(0, 4).join(', ')}${running.length > 4 ? ' and more' : ''}.` : undefined,
    buttons: [{ title: 'Cancel' }, { title: 'Close', value: true, kind: 'primary' }],
  });
}

async function closeWindow(sure) {
  if (!sure && !await mayClose([...panes.keys()], 'this window')) return focus();
  await api('DELETE', 'window' + here).catch(() => { if (!tabs.length) newTab(); });
}

async function detach(tab) {
  const plain = plainTab(tab);
  const at = tabs.indexOf(tab);
  tabs.splice(at, 1);
  if (active === tab) { active = undefined; select(tabs[Math.min(at, tabs.length - 1)]); }
  drawTabs();
  await save(true);
  for (const l of leaves(tab.root)) {
    panes.get(l.pane)?.view.close();
    panes.delete(l.pane);
  }
  tab.view.remove();
  await api('POST', 'window', { layout: { tabs: [plain], active: 0 } }).catch(e => toast('No window opened', e.message, { error: true }));
}

// Panes.

// mount shows the panes of a tab that do not show yet.
function mount(tab) {
  for (const leaf of leaves(tab.root)) {
    if (panes.has(leaf.pane)) continue;
    const element = h('div');
    tab.view.append(element);
    const p = { id: leaf.pane, tab, leaf, profile: leaf.profile, element, state: {}, order: ++clock };
    panes.set(p.id, p);
    p.view = new Pane(element, {
      url: `api/panes/${p.id}/socket${here}`,
      optionAsMeta: config.settings.optionAsMeta,
      text: true,
      keydown: e => act(keys.find(e)),
      on: m => happened(p, m),
    });
    element.addEventListener('mouseenter', () => { if (config.settings.focusFollowsMouse && p.tab.focus !== p.id && !covered()) focusPane(p.id); });
  }
}

function drop(id) {
  const p = panes.get(id);
  if (!p) return;
  p.view.close();
  p.element.remove();
  panes.delete(id);
  api('DELETE', 'panes/' + id).catch(() => {});
}

// place puts the panes and what divides them where they belong.
const dividers = new WeakMap();
function place() {
  const tab = active;
  for (const p of panes.values()) if (p.tab !== tab) p.view.set({ visible: false });
  if (!tab || tab.settings) return;
  const { width, height } = content.getBoundingClientRect();
  const snap = n => Math.round(n * devicePixelRatio) / devicePixelRatio;
  const used = new Set();
  const several = tab.root.split && !tab.zoomed;
  const show = (leaf, x, y, w, h) => {
    const p = panes.get(leaf.pane);
    Object.assign(p.element.style, { left: x + 'px', top: y + 'px', width: w + 'px', height: h + 'px', display: '' });
    p.rect = { x, y, w, h };
    p.view.set({ visible: true, covered: covered() || !!p.find, dim: !!several && tab.focus !== p.id });
    if (p.find) Object.assign(p.find.element.style, { top: y + 8 + 'px', right: width - x - w + 18 + 'px' });
  };
  const walk = (n, x, y, w, h) => {
    if (!n.split) return show(n, x, y, w, h);
    let d = dividers.get(n);
    if (!d) dividers.set(n, d = divider(tab, n));
    d.className = 'divider ' + n.split;
    used.add(d);
    n.box = { x, y, w, h };
    if (n.split === 'row') {
      const a = snap((w - 1) * n.ratio);
      Object.assign(d.style, { left: x + a + 'px', top: y + 'px', height: h + 'px', width: '' });
      walk(n.a, x, y, a, h);
      walk(n.b, x + a + 1, y, w - a - 1, h);
    } else {
      const a = snap((h - 1) * n.ratio);
      Object.assign(d.style, { left: x + 'px', top: y + a + 'px', width: w + 'px', height: '' });
      walk(n.a, x, y, w, a);
      walk(n.b, x, y + a + 1, w, h - a - 1);
    }
  };
  if (tab.zoomed) {
    for (const l of leaves(tab.root)) {
      const p = panes.get(l.pane);
      if (l.pane === tab.zoomed) show(l, 0, 0, width, height);
      else {
        p.element.style.display = 'none';
        p.view.set({ visible: false });
      }
    }
  } else walk(tab.root, 0, 0, width, height);
  for (const d of tab.view.querySelectorAll('.divider')) if (!used.has(d)) d.remove();
  for (const d of used) if (!d.isConnected) tab.view.append(d);
}

const least = 48; // pixels that a pane keeps

function setRatio(n, ratio) {
  const size = n.split === 'row' ? n.box.w : n.box.h;
  const edge = Math.min(least / size, .5);
  n.ratio = Math.min(Math.max(ratio, edge), 1 - edge);
}

function divider(tab, n) {
  return h('div', {
    ondblclick: () => { n.ratio = .5; place(); save(); },
    onpointerdown: down => {
      if (down.button !== 0) return;
      down.preventDefault();
      const d = down.currentTarget;
      d.setPointerCapture(down.pointerId);
      const row = n.split === 'row', from = row ? down.clientX : down.clientY, ratio = n.ratio;
      d.onpointermove = e => {
        setRatio(n, ratio + ((row ? e.clientX : e.clientY) - from) / (row ? n.box.w : n.box.h));
        place();
      };
      d.onpointerup = d.onpointercancel = () => { d.onpointermove = null; save(); focus(); };
    },
  });
}

async function split(direction) {
  const tab = active, id = tab?.focus, old = leafOf(tab?.root, id);
  if (!old) return;
  const leaf = await start(sameAs(id));
  if (!leaf || !tabs.includes(tab)) return;
  tab.zoomed = undefined;
  // Several splits in the same direction share the space.
  replace(tab, old, { split: direction, ratio: .5, a: old, b: leaf });
  mount(tab);
  tab.focus = leaf.pane;
  place();
  drawTabs();
  save();
  focus();
}

function removePane(id) {
  const p = panes.get(id);
  if (!p) return;
  const { tab } = p, leaf = leafOf(tab.root, id), parent = parentOf(tab.root, leaf);
  if (!parent) return closeTab(tab, true);
  const rest = parent.a === leaf ? parent.b : parent.a;
  replace(tab, parent, rest);
  closeFind(p);
  drop(id);
  if (tab.zoomed === id) tab.zoomed = undefined;
  if (tab.focus === id) {
    // The one that was in use last, of those that get the space.
    tab.focus = leaves(rest).map(l => panes.get(l.pane)).sort((a, b) => b.order - a.order)[0].id;
  }
  place();
  drawTabs();
  save();
  if (tab === active) focus();
}

async function closePane(id = active?.focus) {
  if (active?.settings) return closeTab(active);
  const p = panes.get(id);
  if (!p) return closeWindow();
  if (await mayClose([id], p.tab.root.split ? 'this pane' : 'this tab')) removePane(id);
  else focus();
}

function neighbor(direction) {
  const from = current();
  if (!from || active.zoomed) return;
  const r = from.rect;
  const between = (a1, a2, b1, b2) => Math.min(a2, b2) - Math.max(a1, b1) > 0;
  let best;
  for (const l of leaves(active.root)) {
    const p = panes.get(l.pane), o = p.rect;
    if (p === from) continue;
    const beside = direction === 'Left' || direction === 'Right' ? between(r.y, r.y + r.h, o.y, o.y + o.h) : between(r.x, r.x + r.w, o.x, o.x + o.w);
    const distance = { Left: r.x - o.x - o.w, Right: o.x - r.x - r.w, Up: r.y - o.y - o.h, Down: o.y - r.y - r.h }[direction];
    if (!beside || distance < -1) continue;
    if (!best || distance < best.distance - 1 || Math.abs(distance - best.distance) <= 1 && p.order > best.p.order) best = { p, distance };
  }
  return best?.p;
}

function resizePane(direction) {
  let n = leafOf(active?.root, active?.focus);
  const axis = direction === 'Left' || direction === 'Right' ? 'row' : 'column';
  while (n && (n = parentOf(active.root, n))) {
    if (n.split !== axis) continue;
    setRatio(n, n.ratio + (direction === 'Left' || direction === 'Up' ? -.04 : .04));
    place();
    save();
    return;
  }
}

function cyclePane(step) {
  const all = leaves(active?.root), at = all.findIndex(l => l.pane === active.focus);
  if (all.length > 1) focusPane(all[(at + step + all.length) % all.length].pane);
}

// Events of panes.

let audio;
function beep() {
  audio ??= new AudioContext();
  const now = audio.currentTime, tone = audio.createOscillator(), volume = audio.createGain();
  tone.type = 'triangle';
  tone.frequency.value = 660;
  volume.gain.setValueAtTime(.12, now);
  volume.gain.exponentialRampToValueAtTime(.0001, now + .22);
  tone.connect(volume).connect(audio.destination);
  tone.start(now);
  tone.stop(now + .23);
}

const seen = p => document.hasFocus() && p.tab === active && p.tab.focus === p.id;
const attention = () => { if (!document.hasFocus()) api('POST', 'attention').catch(() => {}); };

function notify(p, title, body) {
  if (!config.settings.notifications || seen(p)) return;
  toast(title || titleOf(p.tab), body, { click: () => { select(p.tab); focusPane(p.id); } });
  attention();
}

async function happened(p, m) {
  switch (m.type) {
    case 'focus':
      if (p.tab === active && p.tab.focus !== p.id) focusPane(p.id);
      return;
    case 'state': {
      const old = p.state;
      p.state = m;
      if (m.dir && m.dir !== p.leaf.dir) { p.leaf.dir = m.dir; save(); }
      if (old.bells !== undefined && m.bells > old.bells) {
        const style = profileOf(p.profile).bellStyle ?? [];
        if (style.includes('sound')) beep();
        if (style.includes('attention')) attention();
        if (style.includes('tab') && !seen(p)) p.tab.bell = true;
      }
      drawTabs();
      if (p.find) countMatches(p);
      return;
    }
    case 'badQuery':
      p.find?.input.classList.add('bad');
      return;
    case 'notify': return notify(p, m.title, m.body);
    case 'command':
      if (m.seconds >= 10) notify(p, m.code ? `Command failed with code ${m.code}` : 'Command finished', titleOf(p.tab));
      return;
    case 'copy': return void navigator.clipboard?.writeText(m.text).catch(() => {});
    case 'paste': {
      const text = await navigator.clipboard?.readText().catch(() => '');
      if (text) p.view.send({ type: 'paste', text });
      return;
    }
    case 'askPaste':
      if (await ask({
        title: 'Let the program read the clipboard?', text: 'A program in this pane wants to have what you copied.',
        buttons: [{ title: 'Allow', value: true }, { title: 'Don’t Allow', kind: 'primary' }],
      })) p.view.command('allowPaste');
      else p.view.command('denyPaste');
      return focus();
    case 'confirmPaste': {
      const yes = await ask({
        title: m.large ? 'Paste a long text?' : `Paste ${m.lines} lines?`,
        text: m.large ? `It has ${m.text.length.toLocaleString()} characters.` : 'The shell may run each line at once.',
        code: m.text.length > 2000 ? m.text.slice(0, 2000) + '…' : m.text,
        buttons: [{ title: 'Cancel' }, { title: 'Paste', value: true, kind: 'primary' }],
      });
      if (yes) p.view.send({ type: 'paste', text: m.text, confirmed: true });
      return focus();
    }
    case 'open': return void window.open(m.uri, '_blank', 'noopener');
    case 'exitKey': return m.close ? removePane(p.id) : void api('POST', `panes/${p.id}/restart`).catch(e => toast('It did not start', e.message, { error: true }));
    case 'menu': return paneMenu(p, m);
  }
}

let mouse = { x: 0, y: 0 };
window.addEventListener('mousedown', e => { mouse = { x: e.clientX, y: e.clientY }; }, true);

async function paneMenu(p, m) {
  focusPane(p.id);
  const several = !!p.tab.root.split;
  const command = await menu([
    ...m.link ? [{ title: 'Open Link', command: 'openLink' }, { title: 'Copy Link', command: 'copyLink' }, { separator: true }] : [],
    { title: 'Copy', command: 'copy', disabled: !m.selected },
    { title: 'Paste', command: 'paste' },
    { title: 'Select All', command: 'selectAll' },
    { title: 'Find…', command: 'find' },
    { separator: true },
    { title: 'Split Right', command: 'splitRight' },
    { title: 'Split Down', command: 'splitDown' },
    ...several ? [{ title: p.tab.zoomed ? 'Show All Panes' : 'Zoom Pane', command: 'zoomPane' }] : [],
    { title: several ? 'Close Pane' : 'Close Tab', command: 'closePane' },
    { separator: true },
    { title: 'Clear', command: 'clear' },
    { title: 'Settings…', command: 'settings' },
  ], { ...mouse, native: config.native }).catch(() => {});
  if (command === 'openLink') happened(p, { type: 'open', uri: m.link });
  else if (command === 'copyLink') p.view.command('copyText', { text: m.link });
  else if (command) act(command);
  if (!covered() && !p.find) focus();
}

// Search.

function openFind(p) {
  if (!p) return;
  if (!p.find) {
    const input = h('input', { type: 'text', placeholder: 'Find', spellcheck: false, 'aria-label': 'Find' });
    const options = { case: false, word: false, regexp: false };
    const go = () => { input.classList.remove('bad'); p.view.send({ type: 'find', text: input.value, ...options }); };
    const toggle = (name, title, text) => {
      const b = h('button', { className: 'tool', title, 'aria-pressed': 'false', onclick: () => {
        options[name] = !options[name];
        b.setAttribute('aria-pressed', options[name]);
        go();
        input.focus();
      } }, text);
      return b;
    };
    const count = h('span', { className: 'count' });
    const tool = (name, title, fn) => h('button', { className: 'tool', title, onclick: () => { fn(); if (p.find) input.focus(); } }, icon(name));
    const element = h('div', { className: 'find', onmousedown: e => { if (e.target !== input) e.preventDefault(); } }, input, count,
      toggle('case', 'Match Case', 'Aa'), toggle('word', 'Whole Words', 'W'), toggle('regexp', 'Regular Expression', '.*'),
      tool('up', 'Previous', () => p.view.command('match', { dir: -1 })), tool('down', 'Next', () => p.view.command('match', { dir: 1 })), tool('close', 'Close', () => closeFind(p)));
    input.addEventListener('input', go);
    input.addEventListener('keydown', e => {
      if (e.key === 'Enter' && !e.isComposing) p.view.command('match', { dir: e.shiftKey ? 1 : -1 });
      else if (e.key === 'Escape') { closeFind(p); focus(); }
      else return;
      e.preventDefault();
      e.stopPropagation();
    });
    p.find = { element, input, count, go };
    p.tab.view.append(element);
    place();
  }
  p.find.input.focus();
  p.find.input.select();
}

function countMatches(p) {
  const { matches, more, current } = p.state;
  p.find.count.textContent = !p.find.input.value ? '' : matches ? `${current || '–'} of ${matches}${more ? '+' : ''}` : more ? '…' : 'None';
}

function closeFind(p) {
  if (!p.find) return;
  p.find.element.remove();
  p.find = undefined;
  p.view.send({ type: 'find', text: '' });
  place();
  focus();
}

// Actions.

function step(by) { select(tabs[(tabs.indexOf(active) + by + tabs.length) % tabs.length]); }
function moveTab(by) {
  const at = tabs.indexOf(active), to = at + by;
  if (to < 0 || to >= tabs.length) return;
  tabs.splice(at, 1);
  tabs.splice(to, 0, active);
  drawTabs();
  save();
}

const shown = () => config.profiles.filter(p => !p.hidden);

async function profileMenu() {
  const r = $('more').getBoundingClientRect();
  const command = await menu([
    ...shown().map(p => ({ title: p.name, command: 'profile:' + p.id, icon: profileIcon(p) })),
    { separator: true }, { title: 'Command Palette', command: 'palette', icon: icon('search') },
    { title: 'Settings', command: 'settings', icon: icon('settings') },
  ], { x: r.left - 30, y: r.bottom + 4, native: config.native }).catch(() => {});
  if (command?.startsWith('profile:')) newTab({ profile: command.slice(8) });
  else if (command) act(command);
  else focus();
}

async function palette() {
  const list = [
    ...config.actions.filter(a => !/^(tab\d|newTabProfile\d|lastTab|palette)$/.test(a.id)).map(a => ({ name: a.name, keys: keys.of.get(a.id)[0], value: () => act(a.id) })),
    ...shown().map(p => ({ name: 'New Tab: ' + p.name, icon: profileIcon(p), value: () => newTab({ profile: p.id }) })),
    ...tabs.filter(t => t !== active).map(t => ({ name: 'Go to Tab: ' + titleOf(t), value: () => select(t) })),
  ];
  const run = await pick(list, 'Search for a command');
  focus();
  run?.();
}

function settings() {
  let tab = tabs.find(t => t.settings);
  if (!tab) {
    tab = addTab({ settings: true });
    tab.close = openSettings(tab.view, { api, toast, mac });
  }
  select(tab);
}

const inPane = (name, more) => () => current()?.view.command(name, more);
const handlers = {
  newTab: () => newTab(), newWindow: () => api('POST', 'window', sameAs(active?.focus)).catch(e => toast('No window opened', e.message, { error: true })),
  duplicateTab: () => active && !active.settings && newTab(sameAs(active.focus), active), renameTab: () => rename(active),
  closePane: () => closePane(), closeTab: () => active && closeTab(active), closeOtherTabs: () => closeTabs(tabs.filter(t => t !== active)),
  closeWindow: () => closeWindow(), nextTab: () => step(1), previousTab: () => step(-1), moveTabLeft: () => moveTab(-1), moveTabRight: () => moveTab(1),
  lastTab: () => select(tabs.at(-1)), profileMenu, palette, settings,
  splitRight: () => split('row'), splitDown: () => split('column'), nextPane: () => cyclePane(1), previousPane: () => cyclePane(-1),
  zoomPane: () => {
    if (!active?.root?.split) return;
    active.zoomed = active.zoomed ? undefined : active.focus;
    place();
    focus();
  },
  equalizePanes: () => {
    const even = n => {
      if (!n?.split) return;
      // All panes in one direction get the same.
      const count = (m, axis) => m.split === axis ? count(m.a, axis) + count(m.b, axis) : 1;
      const a = count(n.a, n.split), b = count(n.b, n.split);
      n.ratio = a / (a + b);
      even(n.a);
      even(n.b);
    };
    even(active?.root);
    place();
    save();
  },
  copy: inPane('copy'), paste: inPane('paste'), selectAll: inPane('selectAll'), selectOutput: inPane('selectOutput'),
  find: () => openFind(current()), findNext: inPane('match', { dir: 1 }), findPrevious: inPane('match', { dir: -1 }),
  clear: inPane('clear'), reset: inPane('reset'),
  scrollUp: inPane('scroll', { dir: -1 }), scrollDown: inPane('scroll', { dir: 1 }),
  scrollPageUp: inPane('page', { dir: -1 }), scrollPageDown: inPane('page', { dir: 1 }),
  scrollTop: inPane('top'), scrollBottom: inPane('bottom'), previousPrompt: inPane('prompt', { dir: -1 }), nextPrompt: inPane('prompt', { dir: 1 }),
  increaseFont: inPane('zoom', { dir: 1 }), decreaseFont: inPane('zoom', { dir: -1 }), resetFont: inPane('zoom', { dir: 0 }),
};
for (const d of ['Left', 'Right', 'Up', 'Down']) {
  handlers['focus' + d] = () => { const p = neighbor(d); if (p) focusPane(p.id); };
  handlers['resize' + d] = () => resizePane(d);
}
for (let i = 1; i <= 9; i++) {
  handlers['tab' + i] = () => select(tabs[i - 1]);
  handlers['newTabProfile' + i] = () => { const p = shown()[i - 1]; if (p) newTab({ profile: p.id }); };
}

// act runs an action and reports whether there is one.
function act(id) {
  const run = handlers[id];
  if (!run || covered() && !config.native && document.querySelector('.cover')) return false;
  run();
  return true;
}

window.addEventListener('keydown', e => {
  if (e.defaultPrevented) return;
  const id = keys?.find(e);
  if (!id) return;
  const typing = e.target.closest?.('input, textarea, select, [contenteditable]');
  const group = config.actions.find(a => a.id === id).group;
  if ((typing || active?.settings) && (group === 'Scroll' || group === 'Edit' && !id.startsWith('find'))) return;
  if (act(id)) e.preventDefault();
});

// From the menu bar.
window.addEventListener('shell:command', e => act({ 'actual-size': 'resetFont', 'zoom-in': 'increaseFont', 'zoom-out': 'decreaseFont' }[e.detail] ?? e.detail));

// The host keeps the layout, for reloading the page and for the next start.

const plainNode = n => n.split ? { split: n.split, ratio: n.ratio, a: plainNode(n.a), b: plainNode(n.b) } : { pane: n.pane, profile: n.profile, dir: n.dir };
const plainTab = t => ({ title: t.title, color: t.color, root: plainNode(t.root), focus: t.focus });
let saving;
function save(now) {
  clearTimeout(saving);
  const send = () => {
    const list = tabs.filter(t => !t.settings);
    return api('PUT', 'layout' + here, { tabs: list.map(plainTab), active: Math.max(list.indexOf(active), 0) }).catch(() => {});
  };
  if (now) return send();
  saving = setTimeout(send, 200);
}

function cleaned(n, keep) {
  if (!n?.split) return n?.pane && keep(n) ? n : undefined;
  const a = cleaned(n.a, keep), b = cleaned(n.b, keep);
  return a && b ? { ...n, a, b } : a ?? b;
}

async function open(layout, keep) {
  for (const t of layout?.tabs ?? []) {
    const root = cleaned(t.root, keep);
    if (!root) continue;
    const all = leaves(root);
    mount(addTab({ title: t.title, color: t.color, root, focus: (all.find(l => l.pane === t.focus) ?? all[0]).pane }));
  }
  select(tabs[layout?.active] ?? tabs[0]);
}

function configure(s) {
  config = s;
  keys = new Keys(s.actions, s.settings.keybindings);
  document.documentElement.dataset.theme = s.dark ? 'dark' : 'light';
  for (const p of panes.values()) p.view.options.optionAsMeta = s.settings.optionAsMeta;
  const title = id => { const k = keys.of.get(id)[0]; return k ? ` (${k})` : ''; };
  $('add').title = 'New Tab' + title('newTab');
  drawTabs();
}

async function main() {
  $('add').append(icon('plus'));
  $('more').append(icon('down'));
  $('add').onclick = () => newTab();
  $('more').onclick = profileMenu;
  for (const id of ['bar', 'add', 'more']) $(id).addEventListener('mousedown', e => { if (!e.target.closest('[contenteditable]')) e.preventDefault(); });
  document.addEventListener('contextmenu', e => { if (!e.target.closest('input, textarea, [contenteditable]')) e.preventDefault(); });
  onCover(() => { place(); if (!covered()) focus(); });
  new ResizeObserver(place).observe(content);
  window.addEventListener('focus', () => { if (active) { active.bell = false; drawTabs(); } });

  const state = await api('GET', 'state' + here);
  configure(state.settings);
  if (config.problem) toast('The settings file has a mistake', config.problem, { error: true, time: 15000 });
  const events = new EventSource('api/events' + here);
  events.onmessage = async e => {
    const m = JSON.parse(e.data);
    if (m.type === 'settings') {
      configure(m.settings);
      window.dispatchEvent(new Event('terminal:settings'));
      if (config.problem) toast('The settings file has a mistake', config.problem, { error: true });
    } else if (m.type === 'closed') removePane(m.pane);
    else if (m.type === 'open') newTab(m.request);
  };

  const alive = new Set(state.alive);
  if (state.layout) await open(state.layout, l => alive.has(l.pane));
  if (state.open?.layout) await open(state.open.layout, () => true);
  else if (state.open) await newTab(state.open);
  if (!tabs.length && state.restore) {
    // The programs of the last time start again where they were.
    const jobs = [];
    const collect = n => n?.split ? (collect(n.a), collect(n.b)) : n && jobs.push(n);
    for (const t of state.restore.tabs ?? []) {
      collect(t.root);
      t.leaf = leafOf(t.root, t.focus);
    }
    await Promise.all(jobs.map(async leaf => {
      const started = await start({ profile: leaf.profile, dir: leaf.dir });
      leaf.pane = started?.pane;
    }));
    for (const t of state.restore.tabs ?? []) t.focus = t.leaf?.pane;
    await open(state.restore, () => true);
  }
  if (!tabs.length) await newTab();
}

main().catch(e => { document.body.textContent = e.stack; });
