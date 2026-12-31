import commands from './lucide/icons.js';

// Icons with strokes of the text's color.
const paths = {
  plus: '<path d="M8 3v10M3 8h10"/>',
  down: '<path d="m4 6 4 4 4-4"/>',
  up: '<path d="m4 10 4-4 4 4"/>',
  close: '<path d="m4 4 8 8M12 4l-8 8"/>',
  terminal: '<path d="m3 4.5 3.5 3.5L3 11.5M8.5 12H13"/>',
  powershell: '<path d="m4 4 4.5 4L4 12M9 12h4"/>',
  linux: '<rect x="2" y="3" width="12" height="10" rx="2"/><path d="m5 6.5 2 1.5-2 1.5M9 10h2"/>',
  remote: '<circle cx="8" cy="8" r="6"/><path d="M2 8h12M8 2c4 4 4 8 0 12M8 2C4 6 4 10 8 14"/>',
  settings: '<path d="M2 4.5h6M12 4.5h2M2 11.5h2M8 11.5h6"/><circle cx="10" cy="4.5" r="2"/><circle cx="6" cy="11.5" r="2"/>',
  rocket: '<path d="M8 2v3M8 11v3M2 8h3M11 8h3M4 4l2 2M10 10l2 2M12 4l-2 2M6 10l-2 2"/>',
  palette: '<circle cx="8" cy="8" r="6"/><circle cx="6" cy="6" r=".6"/><circle cx="10.2" cy="6" r=".6"/><circle cx="5.4" cy="9.4" r=".6"/><path d="M8 14c-1.5-1.8.5-2.6 2-2.6h1.8"/>',
  pointer: '<path d="m4 3 8.5 4-3.7 1.4L7.4 12z"/>',
  swatch: '<rect x="2.5" y="2.5" width="4.6" height="4.6" rx="1"/><rect x="8.9" y="2.5" width="4.6" height="4.6" rx="1"/><rect x="2.5" y="8.9" width="4.6" height="4.6" rx="1"/><rect x="8.9" y="8.9" width="4.6" height="4.6" rx="1"/>',
  keyboard: '<rect x="1.5" y="4" width="13" height="8.5" rx="1.5"/><path d="M4 6.8h.01M6.7 6.8h.01M9.3 6.8h.01M12 6.8h.01M5 10h6"/>',
  layers: '<path d="m8 2 6 3.2-6 3.2-6-3.2zM2 8.3l6 3.2 6-3.2M2 11l6 3 6-3"/>',
  reset: '<path d="M3 8a5 5 0 1 0 1.6-3.7L3 5.8M3 2.8v3h3"/>',
  search: '<circle cx="7" cy="7" r="4.5"/><path d="m10.5 10.5 3 3"/>',
  file: '<path d="M9 2H4.5A1.5 1.5 0 0 0 3 3.5v9A1.5 1.5 0 0 0 4.5 14h7a1.5 1.5 0 0 0 1.5-1.5V6zM9 2v4h4"/>',
  copy: '<rect x="5.5" y="5.5" width="8" height="8" rx="1.5"/><path d="M10.5 3.5v-.3A1.2 1.2 0 0 0 9.300 2H3.700A1.700 1.700 0 0 0 2 3.700v5.600a1.200 1.200 0 0 0 1.200 1.200h.3"/>',
  trash: '<path d="M3 4.5h10M6.500 4.500V3h3v1.500M4.500 4.500l.5 8.500h6l.5-8.500"/>',
  folder: '<path d="M2 5V4a1 1 0 0 1 1-1h3l1.500 1.500H13a1 1 0 0 1 1 1V12a1 1 0 0 1-1 1H3a1 1 0 0 1-1-1z"/>',
};

const shells = { pwsh: 'powershell', powershell: 'powershell', linux: 'linux', ssh: 'remote' };

function draw(content, size, stroke) {
  const t = document.createElement('template');
  t.innerHTML = `<svg class="icon" viewBox="0 0 ${size} ${size}" fill="none" stroke="currentColor" stroke-width="${stroke}" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${content}</svg>`;
  return t.content.firstChild;
}

export const icon = name => draw(paths[name] ?? paths.terminal, 16, 1.4);

// commandIcon is the one of an action or of another command in a menu, if it
// has one. Native menus have their own, see icons in menu.go.
export const commandIcon = command => commands[command] && draw(commands[command], 24, 2);

// profileIcon is what the user chose, some text such as an emoji, or one for
// the shell.
export function profileIcon(profile) {
  const name = profile?.icon ?? '';
  if (name && !/^[\w-]+$/.test(name)) {
    const span = document.createElement('span');
    span.className = 'icon emoji';
    span.textContent = [...new Intl.Segmenter().segment(name)][0]?.segment ?? '';
    return span;
  }
  return icon(paths[name] ? name : shells[name] ?? 'terminal');
}
