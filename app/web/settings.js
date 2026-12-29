// The settings page. It edits the settings file: what is not set there comes
// from the defaults, and an arrow brings a value back to them.
import { ask, h } from './ui.js';
import { icon, profileIcon } from './icons.js';
import { Keys, chord, record } from './keys.js';

const get = (o, path) => path.split('.').reduce((v, k) => v?.[k], o);
function set(o, path, value) {
  const parts = path.split('.'), last = parts.pop();
  for (const k of parts) o = o[k] ??= {};
  if (value === undefined) delete o[last];
  else o[last] = value;
}

const palette = ['black', 'red', 'green', 'yellow', 'blue', 'purple', 'cyan', 'white'];
const names = { foreground: 'Text', background: 'Background', cursorColor: 'Cursor', selectionBackground: 'Selection' };
for (const c of palette) {
  names[c] = c[0].toUpperCase() + c.slice(1);
  names['bright' + names[c]] = 'Bright ' + c;
}

export function openSettings(root, { api, toast, mac }) {
  let data, page = 'general', saving, own = 0;
  const nav = h('nav'), inner = h('div', { className: 'inner' }), scroll = h('div', { className: 'page', tabIndex: -1, style: { outline: 'none' } }, inner);
  root.append(h('div', { className: 'settings' }, nav, scroll));

  // Changes.

  async function load() {
    data = await api('GET', 'settings');
    draw();
  }

  // change edits the file and saves it, for the panes to show it right away.
  function change(edit, redraw = true) {
    const raw = structuredClone(data.raw);
    edit(raw);
    data.raw = raw;
    own++;
    clearTimeout(saving);
    saving = setTimeout(async () => {
      try {
        await api('PUT', 'settings', raw);
      } catch (e) {
        toast('Not saved', e.message, { error: true });
      }
      if (--own <= 0) own = 0;
      const fresh = await api('GET', 'settings');
      if (own === 0) { data = fresh; if (redraw) draw(); }
    }, redraw ? 0 : 250);
  }

  // entry returns the entry of a profile in the file and makes one if there
  // is none.
  function entry(raw, id, make = true) {
    const list = (raw.profiles ??= {}).list ??= [];
    let e = list.find(p => p.id === id);
    if (!e && make) {
      const p = data.profiles.find(p => p.id === id);
      list.push(e = { id, ...p?.source ? { source: p.source } : {} });
    }
    return e;
  }

  // Controls. They get a value and tell about new ones.

  const controls = {
    toggle: (v, put, { label }) => h('input', { type: 'checkbox', className: 'switch', role: 'switch', 'aria-label': label, checked: !!v, onchange: e => put(e.target.checked) }),
    choice: (v, put, { options, label }) => {
      if (options.length <= 4 && options.every(([, name]) => name.length < 12)) {
        return h('div', { className: 'segments', role: 'group', 'aria-label': label }, options.map(([value, name]) =>
          h('button', { 'aria-pressed': String(value === v), onclick: () => put(value) }, name)));
      }
      return h('select', { className: 'field', 'aria-label': label, onchange: e => put(options[e.target.selectedIndex][0]) },
        (options.some(([o]) => o === v) || v === undefined ? options : options.concat([[v, v]])).map(([value, name]) => h('option', { selected: value === v }, name)));
    },
    number: (v, put, { min, max, step = 1, unit, label }) => [h('input', {
      type: 'number', className: 'field', 'aria-label': label, value: v, min, max, step,
      onchange: e => { const n = e.target.valueAsNumber; if (Number.isFinite(n)) put(Math.min(Math.max(n, min), max)); },
    }), unit],
    text: (v, put, { placeholder, label }) => h('input', { className: 'field', 'aria-label': label, value: v ?? '', placeholder, spellcheck: false, onchange: e => put(e.target.value) }),
    folder: (v, put, o) => [controls.text(v, put, o), data.native && h('button', { className: 'button', onclick: async () => {
      const { dir } = await api('POST', 'folder').catch(() => ({}));
      if (dir) put(dir);
    } }, icon('folder'), 'Browse')],
    color: (v, put, { label }) => h('input', { type: 'color', 'aria-label': label, value: v || '#808080', onchange: e => put(e.target.value) }),
    checks: (v, put, { options }) => h('div', { className: 'checks' }, options.map(([value, name]) => h('label', {}, h('input', {
      type: 'checkbox', checked: v?.includes(value), onchange: e => put(e.target.checked ? [...v ?? [], value] : v.filter(x => x !== value)),
    }), name))),
  };

  function row(title, about, control, { changed, undo, wide } = {}) {
    return h('div', { className: 'row' + (wide ? ' wide' : '') },
      h('div', { className: 'text' }, title, about && h('small', {}, about)),
      h('div', { className: 'control' }, changed && h('button', { className: 'tool undo', title: 'Use the default', 'aria-label': 'Use the default for ' + title, onclick: undo }, icon('reset')), control));
  }

  // setting is a row for a value of the whole application.
  const setting = (path, kind, title, about, o = {}) => row(title, about,
    controls[kind](o.read ? o.read(get(data.settings, path)) : get(data.settings, path), v => change(raw => set(raw, path, o.write ? o.write(v) : v)), { ...o, label: title }),
    { changed: get(data.raw, path) !== undefined, undo: () => change(raw => set(raw, path)) });

  // Pages.

  const pages = {
    general: () => [
      heading('General', ''),
      setting('defaultProfile', 'choice', 'Default profile', 'What a new tab opens', { options: data.profiles.filter(p => !p.hidden).map(p => [p.id, p.name]) }),
      setting('restoreTabs', 'toggle', 'Restore tabs', 'Open the tabs and panes of the last time in their directories'),
      setting('initialCols', 'number', 'Columns of a new window', '', { min: 20, max: 500 }),
      setting('initialRows', 'number', 'Rows of a new window', '', { min: 5, max: 200 }),
      setting('confirmClose', 'choice', 'Ask before closing', 'When a tab, a pane or a window has programs', { options: [['running', 'If running'], ['always', 'Always'], ['never', 'Never']] }),
      section('Programs'),
      setting('shellIntegration', 'toggle', 'Shell integration', 'Shells tell their directory, prompts and commands. For zsh, bash, fish and PowerShell; new panes have it'),
      setting('notifications', 'toggle', 'Notifications', 'From programs, and when a long command ended in the background'),
      setting('clipboardWrite', 'toggle', 'Programs can copy', 'Also through SSH'),
      setting('clipboardRead', 'choice', 'Programs can read the clipboard', '', { options: [['ask', 'Ask'], ['always', 'Always'], ['never', 'Never']] }),
      section('Settings file'),
      row(h('span', { style: { userSelect: 'text', overflowWrap: 'anywhere' } }, data.path), 'Changes in the file show right away', h('button', { className: 'button danger', onclick: restore }, 'Restore Defaults')),
      h('p', { className: 'lead', style: { marginTop: '24px' } }, `Terminal ${data.version || 'development version'}`),
    ],
    appearance: () => [
      heading('Appearance', ''),
      setting('theme', 'choice', 'Theme', 'Of the window. Profiles can have color schemes for each', { options: [['system', 'System'], ['light', 'Light'], ['dark', 'Dark']] }),
      setting('dimInactivePanes', 'toggle', 'Dim inactive panes', 'When a tab has several'),
    ],
    interaction: () => [
      heading('Interaction', ''),
      setting('copyOnSelect', 'toggle', 'Copy on select', 'Copies text as soon as it is selected'),
      setting('trimBlockSelection', 'toggle', 'Trim block selections', 'Without the spaces at the ends of lines. Hold Alt to select a block'),
      setting('wordDelimiters', 'text', 'Word delimiters', 'Characters where a double click ends the selection'),
      setting('rightClick', 'choice', 'Right click', '', { options: [['menu', 'Menu'], ['paste', 'Paste']] }),
      setting('focusFollowsMouse', 'toggle', 'Focus panes with the mouse', 'Without a click'),
      setting('scrollMultiplier', 'number', 'Scroll speed', '', { min: 10, max: 1000, step: 10, unit: '%' }),
      section('Paste'),
      setting('trimPaste', 'toggle', 'Remove space at the end', ''),
      setting('warnAboutMultiLinePaste', 'toggle', 'Warn about several lines', 'If the program would run them at once'),
      setting('warnAboutLargePaste', 'toggle', 'Warn about long texts', 'Of more than 5 KB'),
      mac && section('Keyboard'),
      mac && setting('optionAsMeta', 'choice', 'Option as Meta', 'Option sends shortcuts to programs instead of typing special characters', { options: [['none', 'Off'], ['left', 'Left'], ['right', 'Right'], ['both', 'Both']] }),
    ],
    schemes: schemesPage,
    keys: keysPage,
    defaults: () => profilePage(null),
  };

  const heading = (title, about) => [h('h1', {}, title), about && h('p', { className: 'lead' }, about)];
  const section = title => h('h2', {}, title);

  async function restore() {
    if (await ask({ title: 'Restore all defaults?', text: 'This removes your profiles, color schemes and key bindings too.', buttons: [{ title: 'Cancel' }, { title: 'Restore', value: true, kind: 'primary' }] })) change(raw => { for (const k in raw) delete raw[k]; });
  }

  // profilePage is for a profile, or with null for what all inherit.
  function profilePage(p) {
    const value = path => get(p ?? data.defaults, path);
    const raw = () => p ? entry(data.raw, p.id, false) : data.raw.profiles?.defaults;
    const edit = fn => change(r => fn(p ? entry(r, p.id) : (r.profiles ??= {}).defaults ??= {}));
    const item = (path, kind, title, about, o = {}) => row(title, about,
      controls[kind](o.read ? o.read(value(path)) : value(path), v => edit(e => set(e, path, o.write ? o.write(v) : v)), { ...o, label: title }),
      { changed: get(raw(), path) !== undefined && !o.fixed, undo: () => edit(e => set(e, path)) });
    const schemes = data.schemes.map(s => [s.name, s.name]).sort((a, b) => a[0].localeCompare(b[0]));
    const list = data.fonts.includes('Cascadia Mono') ? data.fonts : ['Cascadia Mono', ...data.fonts];
    const scheme = data.schemes.find(s => s.name === value('colorScheme')[data.dark ? 'dark' : 'light']) ?? data.schemes[0];
    // The two schemes are one value in the file, or an object.
    const setScheme = side => v => edit(e => { e.colorScheme = { ...value('colorScheme'), [side]: v }; });

    return [
      heading(p ? p.name : 'Defaults', p ? '' : 'What all profiles have unless they set it'),
      p && h('div', { className: 'buttons', style: { justifyContent: 'flex-start', margin: '10px 0' } },
        h('button', { className: 'button', onclick: () => duplicate(p) }, icon('copy'), 'Duplicate'),
        !p.source && h('button', { className: 'button danger', onclick: () => remove(p) }, icon('trash'), 'Delete')),
      p && [
        item('name', 'text', 'Name', '', { fixed: !p.source }),
        item('command', 'text', 'Command', 'The program and its arguments. The shell of your account if empty', { placeholder: 'Shell' }),
        item('startingDirectory', 'folder', 'Starting directory', 'The one of the pane before, or your home directory, if empty', { placeholder: 'Automatic' }),
        item('icon', 'text', 'Icon', 'An emoji, or some letter', { placeholder: 'Automatic' }),
        item('hidden', 'toggle', 'Hide from menus', ''),
      ],
      section('Text'),
      preview(value, scheme),
      item('font.family', 'choice', 'Font', '', { options: list.map(f => [f, f]) }),
      item('font.size', 'number', 'Size', '', { min: 5, max: 120, step: .5 }),
      item('font.weight', 'choice', 'Weight', '', { options: [[200, 'Extra Light'], [300, 'Light'], [350, 'Semi Light'], [400, 'Normal'], [500, 'Medium'], [600, 'Semi Bold'], [700, 'Bold']] }),
      item('font.lineHeight', 'number', 'Line height', '', { min: .8, max: 2, step: .05 }),
      item('font.cellWidth', 'number', 'Cell width', '', { min: .7, max: 2, step: .05 }),
      item('font.ligatures', 'toggle', 'Ligatures', 'For fonts that have them, such as Fira Code'),
      item('intenseTextStyle', 'choice', 'Bold text', '', { options: [['bold', 'Bold'], ['bright', 'Bright'], ['all', 'Both']] }),
      section('Colors'),
      row('In dark mode', '', controls.choice(value('colorScheme.dark'), setScheme('dark'), { options: schemes, label: 'Color scheme in dark mode' }), { changed: raw()?.colorScheme !== undefined, undo: () => edit(e => { delete e.colorScheme; }) }),
      row('In light mode', '', controls.choice(value('colorScheme.light'), setScheme('light'), { options: schemes, label: 'Color scheme in light mode' })),
      section('Cursor and window'),
      item('cursorShape', 'choice', 'Cursor', '', { options: [['bar', 'Bar'], ['block', 'Block'], ['underline', 'Underline']] }),
      item('cursorBlink', 'toggle', 'Blinking cursor', ''),
      item('padding', 'number', 'Padding', '', { min: 0, max: 100, unit: 'px' }),
      item('scrollbar', 'toggle', 'Scroll bar', 'Shows while scrolling'),
      p && item('tabTitle', 'text', 'Tab title', 'Until the program sets one', { placeholder: 'Name of the profile' }),
      p && item('tabColor', 'color', 'Tab color', ''),
      item('suppressApplicationTitle', 'toggle', 'Keep the tab title', 'Programs cannot change it'),
      section('Behavior'),
      item('bellStyle', 'checks', 'Bell', '', { options: [['flash', 'Flash'], ['sound', 'Sound'], ['tab', 'Mark the tab'], ['attention', mac ? 'Dock' : 'Taskbar']] }),
      item('historySize', 'number', 'History', 'Lines to scroll back', { min: 0, max: 1000000, step: 1000 }),
      item('snapOnInput', 'toggle', 'Scroll down when typing', ''),
      item('closeOnExit', 'choice', 'When the program ends', '', { options: [['graceful', 'Close if it had no error'], ['always', 'Always close'], ['never', 'Never close']] }),
      row('Environment', 'One variable per line, as NAME=value', h('textarea', {
        className: 'field', rows: 3, style: { width: '100%', height: 'auto', padding: '7px 9px', resize: 'vertical' }, spellcheck: false, 'aria-label': 'Environment',
        value: Object.entries(value('environment') ?? {}).map(([k, v]) => k + '=' + v).join('\n'),
        onchange: e => {
          const all = Object.fromEntries(e.target.value.split('\n').map(l => l.trim()).filter(l => l.includes('=')).map(l => [l.slice(0, l.indexOf('=')).trim(), l.slice(l.indexOf('=') + 1)]));
          edit(x => { if (Object.keys(all).length) x.environment = all; else delete x.environment; });
        },
      }), { wide: true }),
    ];
  }

  // preview is some text as the profile shows it.
  function preview(value, s) {
    const f = value('font');
    const c = (name, text, style = {}) => h('span', { style: { color: s[name], ...style } }, text);
    const bold = { fontWeight: value('intenseTextStyle') === 'bright' ? f.weight : f.boldWeight };
    return h('div', { className: 'preview', style: {
      background: s.background, color: s.foreground, fontFamily: `"${f.family}", "Cascadia Mono", monospace`, fontSize: f.size + 'px',
      fontWeight: f.weight, lineHeight: 1.2 * f.lineHeight, letterSpacing: `${(f.cellWidth - 1) * .6}em`, fontVariantLigatures: f.ligatures ? 'normal' : 'none',
    } }, c('blue', '~/code'), ' ', c('purple', 'main'), ' ', c('green', '✓'), '\n',
      c('green', '❯'), ' git log ', c('cyan', '--oneline'), ' | head -3\n',
      c('yellow', '3f1c9a2'), ' Draw the terminal ', c('brightBlack', '# !=  ->  >='), '\n', c('red', 'error', bold), c('foreground', ': 0O 1lI', bold), ' ', ...palette.map(p => c(p, '██')));
  }

  function unique(name, taken) {
    let n = name;
    for (let i = 2; taken.includes(n); i++) n = `${name} ${i}`;
    return n;
  }

  function duplicate(p) {
    const id = crypto.randomUUID();
    change(raw => {
      const from = p && entry(raw, p.id, false);
      const copy = { ...structuredClone(from ?? {}), id, name: unique(p ? p.name + ' Copy' : 'New Profile', data.profiles.map(p => p.name)) };
      delete copy.source;
      delete copy.hidden;
      if (p?.command) copy.command = p.command;
      if (p?.icon) copy.icon = p.icon;
      ((raw.profiles ??= {}).list ??= []).push(copy);
    });
    page = 'profile:' + id;
  }

  async function remove(p) {
    if (!await ask({ title: `Delete ${p.name}?`, buttons: [{ title: 'Cancel' }, { title: 'Delete', value: true, kind: 'primary' }] })) return;
    change(raw => { raw.profiles.list = raw.profiles.list.filter(e => e.id !== p.id); });
    page = 'defaults';
  }

  // Color schemes.

  let scheme;
  function schemesPage() {
    const list = data.schemes.toSorted((a, b) => a.name.localeCompare(b.name));
    const s = list.find(s => s.name === scheme) ?? list.find(s => s.name === data.defaults.colorScheme[data.dark ? 'dark' : 'light']) ?? list[0];
    scheme = s.name;
    const builtin = data.builtin.some(b => b.name === s.name), changed = data.raw.schemes?.some(b => b.name === s.name);
    const edit = fn => change(raw => {
      const all = raw.schemes ??= [];
      let e = all.find(e => e.name === s.name);
      if (!e) all.push(e = structuredClone(s));
      fn(e, all);
    });
    const colors = names => h('div', { className: 'colors' }, names.map(([key, title]) => h('label', {}, title, h('input', {
      type: 'color', value: s[key] || (key === 'cursorColor' ? s.foreground : s.brightBlack), onchange: e => edit(x => { x[key] = e.target.value; }),
    }))));
    const value = path => get(data.defaults, path);
    return [
      heading('Color Schemes', 'Profiles choose from these'),
      row('Color scheme', '', controls.choice(s.name, v => { scheme = v; draw(); }, { options: list.map(s => [s.name, s.name]), label: 'Color scheme' })),
      preview(value, s),
      h('div', { className: 'buttons', style: { justifyContent: 'flex-start' } },
        h('button', { className: 'button', onclick: () => {
          const name = unique(s.name + ' Copy', data.schemes.map(s => s.name));
          change(raw => { (raw.schemes ??= []).push({ ...structuredClone(s), name }); });
          scheme = name;
        } }, icon('copy'), 'Duplicate'),
        h('button', { className: 'button', onclick: () => change(raw => set(raw, `profiles.defaults.colorScheme`, { ...data.defaults.colorScheme, [data.dark ? 'dark' : 'light']: s.name })) }, 'Use as Default'),
        changed && h('button', { className: 'button danger', onclick: () => change(raw => { raw.schemes = raw.schemes.filter(e => e.name !== s.name); }) }, icon(builtin ? 'reset' : 'trash'), builtin ? 'Reset' : 'Delete')),
      changed && !builtin && row('Name', '', controls.text(s.name, name => {
        name = name.trim();
        if (!name || data.schemes.some(o => o.name === name)) return draw();
        edit(e => { e.name = name; });
        scheme = name;
      }, { label: 'Name' })),
      section('Window'), colors(['foreground', 'background', 'cursorColor', 'selectionBackground'].map(k => [k, names[k]])),
      section('Colors'), colors(palette.flatMap(c => [[c, names[c]], ['bright' + names[c], names['bright' + names[c]]]])),
    ];
  }

  // Keys.

  function keysPage() {
    const keys = new Keys(data.actions, data.settings.keybindings);
    const groups = Map.groupBy(data.actions, a => a.group);
    const put = (a, list) => change(raw => {
      const all = raw.keybindings ??= {};
      // Another action loses the keys.
      for (const o of data.actions) {
        const has = keys.of.get(o.id);
        if (o !== a && has.some(k => list.includes(k) && !keys.of.get(a.id).includes(k))) all[o.id] = has.filter(k => !list.includes(k));
      }
      all[a.id] = list;
    });
    return [
      heading('Shortcuts', 'Click a shortcut to remove it'),
      ...[...groups].flatMap(([group, actions]) => [section(group), ...actions.map(a => {
        const list = keys.of.get(a.id);
        const add = h('button', { className: 'tool', title: 'Add a shortcut', 'aria-label': 'Add a shortcut for ' + a.name, onclick: () => {
          const field = h('span', { className: 'recording', tabIndex: 0 }, 'Press keys');
          field.addEventListener('keydown', e => {
            e.preventDefault();
            e.stopPropagation();
            if (e.key === 'Escape' && !e.ctrlKey && !e.metaKey && !e.altKey) return field.blur();
            const k = record(e);
            if (k) put(a, [...list.filter(o => o !== k), k]);
          });
          field.addEventListener('blur', () => field.isConnected && field.replaceWith(add));
          add.replaceWith(field);
          field.focus();
        } }, icon('plus'));
        return row(a.name, '', h('div', { className: 'keys' }, list.map(k => h('button', { className: 'chord', title: 'Remove', onclick: () => put(a, list.filter(o => o !== k)) }, chord(k))), add),
          { changed: data.raw.keybindings?.[a.id] !== undefined, undo: () => change(raw => { delete raw.keybindings[a.id]; }) });
      })]),
    ];
  }

  function draw() {
    const top = scroll.scrollTop, before = scroll.dataset.page, focused = document.activeElement?.getAttribute?.('aria-label');
    const link = (id, name, symbol, off) => h('button', {
      'aria-current': page === id ? 'page' : undefined, className: off ? 'off' : '', onclick: () => { page = id; draw(); },
    }, symbol, h('span', {}, name));
    nav.replaceChildren(
      link('general', 'General', icon('rocket')), link('appearance', 'Appearance', icon('palette')), link('interaction', 'Interaction', icon('pointer')),
      link('schemes', 'Color Schemes', icon('swatch')), link('keys', 'Shortcuts', icon('keyboard')),
      h('h3', {}, 'Profiles'), link('defaults', 'Defaults', icon('layers')),
      ...data.profiles.map(p => link('profile:' + p.id, p.name, profileIcon(p), p.hidden)),
      h('button', { onclick: () => duplicate(null) }, icon('plus'), h('span', {}, 'New Profile')));
    const p = data.profiles.find(p => 'profile:' + p.id === page);
    const content = p ? profilePage(p) : (pages[page] ?? pages.general)();
    inner.replaceChildren(...[data.problem && h('div', { className: 'note' }, 'The settings file has a mistake: ' + data.problem), ...content].flat(3).filter(Boolean));
    scroll.dataset.page = page;
    if (before === page) {
      scroll.scrollTop = top;
      if (focused) inner.querySelector(`[aria-label="${CSS.escape(focused)}"]`)?.focus({ preventScroll: true });
    } else scroll.scrollTop = 0;
  }

  load().catch(e => toast('The settings do not load', e.message, { error: true }));
  const changed = () => { if (own === 0) load(); };
  window.addEventListener('terminal:settings', changed);
  return () => window.removeEventListener('terminal:settings', changed);
}
