// A terminal in an element of the page. The host has the program and draws
// its screen (see package pane): on a native surface above the page, or on
// the canvas here. This passes on where the pane is, keys and the mouse.

const mac = /Mac/.test(navigator.platform);
const Shift = 1, Alt = 2, Control = 4, Super = 8, CapsLock = 64, NumLock = 128;

export function modifiers(e) {
  let m = 0;
  if (e.shiftKey) m |= Shift;
  if (e.altKey) m |= Alt;
  if (e.ctrlKey) m |= Control;
  if (e.metaKey) m |= Super;
  if (e.getModifierState?.('CapsLock')) m |= CapsLock;
  if (e.getModifierState?.('NumLock')) m |= NumLock;
  return m;
}

// bases has the characters of the keys without modifiers, as far as they are
// known: the layout is asked for them, or learned from what is typed.
const bases = new Map();
const shifted = new Map(); // and with Shift
navigator.keyboard?.getLayoutMap?.().then(layout => layout.forEach((key, code) => bases.set(code, key))).catch(() => {});

function learn(e) {
  if (e.key.length !== 1 || e.altKey || e.getModifierState?.('AltGraph')) return;
  if (!e.shiftKey && !e.getModifierState?.('CapsLock')) {
    if (!e.ctrlKey || e.key >= ' ') bases.set(e.code, e.key);
  } else {
    if (e.shiftKey && !e.ctrlKey && !e.getModifierState?.('CapsLock')) shifted.set(e.code, e.key);
    if (!bases.has(e.code) && e.key.toLowerCase() !== e.key.toUpperCase()) bases.set(e.code, e.key.toLowerCase());
  }
}

const plain = '`1234567890-=[]\\;\',./', withShift = '~!@#$%^&*()_+{}|:"<>?';
function shiftKey(code, base) {
  const at = plain.indexOf(base);
  return shifted.get(code) ?? (at >= 0 ? withShift[at] : base.toUpperCase());
}

export function baseKey(e) {
  if (bases.has(e.code)) return bases.get(e.code);
  if (/^Key[A-Z]$/.test(e.code)) return e.code[3].toLowerCase();
  if (/^Digit\d$/.test(e.code)) return e.code[5];
  return '';
}

export class Pane {
  // options: url of the pane's WebSocket; optionAsMeta: none, left, right or
  // both; keydown(event) returns true for a key that is not for the program;
  // on(event) gets what happens. text puts the text that shows into the page
  // too, for screen readers. config is the name of a configuration of the
  // host. A page that has the program itself (Remote in the host) writes the
  // output each time after a "connected" event, and gets "input" events.
  constructor(element, options) {
    this.element = element;
    this.options = options;
    this.state = {};
    this.images = new Map();
    this.focused = false;
    this.covered = false;
    this.visible = true;
    this.dim = false;
    this.sides = { Alt: 0, Shift: 0, Control: 0, Meta: 0 };
    this.stop = new AbortController();

    element.classList.add('pane');
    this.canvas = document.createElement('canvas');
    this.input = document.createElement('textarea');
    for (const [name, value] of Object.entries({
      autocomplete: 'off', autocapitalize: 'off', autocorrect: 'off', spellcheck: 'false', 'aria-label': 'Terminal', rows: 1,
    })) this.input.setAttribute(name, value);
    Object.assign(element.style, { position: 'absolute', overflow: 'hidden' });
    Object.assign(this.canvas.style, { position: 'absolute', left: 0, top: 0, imageRendering: 'pixelated', pointerEvents: 'none' });
    // It takes text at the cursor, for input methods to show there. Nobody
    // sees it: the host draws what they compose.
    Object.assign(this.input.style, {
      position: 'absolute', width: '1px', height: '1em', padding: 0, border: 0, margin: 0, outline: 'none', resize: 'none',
      opacity: 0, overflow: 'hidden', whiteSpace: 'pre', pointerEvents: 'none', caretColor: 'transparent',
    });
    element.append(this.canvas, this.input);
    if (options.text) {
      this.text = document.createElement('pre');
      this.text.setAttribute('aria-label', 'Screen');
      Object.assign(this.text.style, { position: 'absolute', inset: 0, margin: 0, overflow: 'hidden', opacity: 0, pointerEvents: 'none', userSelect: 'none', contain: 'strict' });
      element.append(this.text);
    }

    this.listenKeys();
    this.listenMouse();
    this.observer = new ResizeObserver(() => this.update());
    this.observer.observe(element);
    this.on(window, 'resize', () => this.update());
    this.on(window, 'focus', () => this.update());
    this.on(window, 'blur', () => this.update());
    this.early = [];
    this.connect();
  }

  on(target, type, fn, options = {}) {
    target.addEventListener(type, fn, { ...options, signal: this.stop.signal });
  }

  connect() {
    const url = new URL(this.options.url, location.href);
    url.protocol = url.protocol.replace('http', 'ws');
    const socket = this.socket = new WebSocket(url);
    socket.binaryType = 'arraybuffer';
    socket.onopen = () => {
      this.last = null;
      this.images.clear();
      if (this.options.config) this.configure(this.options.config);
      if (this.text) this.send({ type: 'mirror' });
      this.update();
      this.options.on?.({ type: 'connected' }, this);
      for (const message of this.early.splice(0)) this.send(message);
    };
    socket.onmessage = e => typeof e.data === 'string' ? this.receive(JSON.parse(e.data)) : this.draw(e.data);
    socket.onclose = () => {
      if (!this.stop.signal.aborted) this.retry = setTimeout(() => this.connect(), 500);
    };
  }

  send(message) {
    if (this.socket.readyState === WebSocket.OPEN) this.socket.send(JSON.stringify(message));
    else if (this.socket.readyState === WebSocket.CONNECTING && ['key', 'text', 'paste'].includes(message.type)) {
      this.early.push(message); // who opens a terminal may type at once
    }
  }

  command(name, more = {}) { this.send({ type: 'command', name, ...more }); }

  configure(name) {
    this.options.config = name;
    this.send({ type: 'configure', name });
  }

  // write shows output of the program. replay is for old output: nobody waits
  // for answers to it, and it rings no bell.
  write(text, replay = false) { this.send({ type: 'output', text, replay }); }

  receive(m) {
    if (m.type === 'state') {
      this.state = m;
      this.element.style.background = m.color;
      this.element.style.cursor = m.cursor;
    } else if (m.type === 'caret') {
      Object.assign(this.input.style, { left: m.x + 'px', top: m.y + 'px', height: m.height + 'px' });
    } else if (m.type === 'screen') this.text.textContent = m.text;
    this.options.on?.(m, this);
  }

  // update tells the host where the pane is. Call it when it moved.
  update() {
    const r = this.element.getBoundingClientRect();
    const focused = this.focused && document.hasFocus();
    const size = {
      type: 'size', x: r.left, y: r.top, width: r.width, height: r.height, ratio: devicePixelRatio,
      visible: this.visible && r.width > 0, focused, dim: this.dim, canvas: this.covered,
    };
    const key = JSON.stringify(size);
    if (key === this.last || this.socket.readyState !== WebSocket.OPEN) return;
    this.last = key;
    this.send(size);
    if (this.watching !== devicePixelRatio) {
      this.watching = devicePixelRatio;
      matchMedia(`(resolution: ${devicePixelRatio}dppx)`).addEventListener('change', () => this.update(), { once: true, signal: this.stop.signal });
    }
  }

  set(properties) {
    Object.assign(this, properties);
    this.update();
  }

  focus() { this.input.focus({ preventScroll: true }); }

  close() {
    this.stop.abort();
    clearTimeout(this.retry);
    this.observer.disconnect();
    this.socket.close();
    this.element.replaceChildren();
  }

  draw(data) {
    const length = new DataView(data).getUint32(0, true);
    const frame = JSON.parse(new TextDecoder().decode(new Uint8Array(data, 4, length)));
    const images = new Map();
    for (const l of frame.layers) {
      const [w, h] = l.size;
      let image = images.get(l.id) ?? this.images.get(l.id);
      if (l.at >= 0) {
        image = new OffscreenCanvas(w, h);
        image.getContext('2d').putImageData(new ImageData(new Uint8ClampedArray(data, 4 + length + l.at, w * h * 4), w, h), 0, 0);
      }
      if (image) images.set(l.id, image);
    }
    this.images = images;
    const [w, h] = frame.size;
    if (this.canvas.width !== w || this.canvas.height !== h) {
      this.canvas.width = w;
      this.canvas.height = h;
    }
    Object.assign(this.canvas.style, { width: w / devicePixelRatio + 'px', height: h / devicePixelRatio + 'px' });
    const context = this.canvas.getContext('2d');
    context.imageSmoothingEnabled = false;
    for (const l of frame.layers) {
      const image = images.get(l.id);
      if (image) context.drawImage(image, ...l.bounds);
    }
    this.frames = (this.frames ?? 0) + 1;
    // An answer for each frame keeps the host from sending more than the
    // page can draw. Hidden pages have no animation frames.
    if (document.hidden) this.send({ type: 'drawn' });
    else requestAnimationFrame(() => this.send({ type: 'drawn' }));
  }

  listenKeys() {
    const input = this.input;
    this.on(input, 'focus', () => { this.focused = true; this.update(); this.options.on?.({ type: 'focus' }, this); });
    this.on(input, 'blur', () => { this.focused = false; this.sides = { Alt: 0, Shift: 0, Control: 0, Meta: 0 }; this.update(); });

    const down = new Set(); // what the program knows of
    const held = e => {
      // Which of the two keys of a modifier are down: 1 left, 2 right.
      if (e.key in this.sides) {
        const side = e.location === 2 ? 2 : 1;
        if (e.type === 'keydown') this.sides[e.key] |= side;
        else this.sides[e.key] &= ~side;
      }
    };
    const event = (e, action) => {
      let mods = modifiers(e), key = e.key, altGraph = e.getModifierState?.('AltGraph') ?? false;
      const base = baseKey(e);
      if (altGraph) mods &= ~(Control | Alt);
      if (mac && e.altKey) {
        const meta = this.options.optionAsMeta ?? 'none';
        const side = this.sides.Alt === 2 ? 'right' : 'left';
        if (meta === 'both' || meta === side) {
          if (base && (key.length === 1 || key === 'Dead')) key = e.shiftKey ? shiftKey(e.code, base) : base;
        } else if (key.length === 1 && !e.ctrlKey && !e.metaKey) altGraph = true;
      }
      let right = 0;
      if (this.sides.Shift === 2) right |= Shift;
      if (this.sides.Alt === 2) right |= Alt;
      if (this.sides.Control === 2) right |= Control;
      if (this.sides.Meta === 2) right |= Super;
      return { type: 'key', key, code: e.code, keyCode: e.keyCode, base, mods, altGraph, onlyRight: right, action };
    };

    this.on(input, 'keydown', e => {
      held(e);
      if (e.isComposing || e.keyCode === 229) return;
      learn(e);
      if (this.options.keydown?.(e, this)) {
        e.preventDefault();
        e.stopPropagation();
        return;
      }
      // The menu bar and the system have shortcuts with these.
      const system = e.metaKey || !mac && e.altKey && (e.code === 'Space' || e.key === 'F4');
      const m = event(e, e.repeat ? 'repeat' : 'down');
      if (m.key === 'Dead' || m.key === 'Process' || m.key === 'Unidentified') return; // the text comes later
      if (!system) e.preventDefault();
      else if (!mac) return;
      down.add(e.code);
      this.send(m);
      if (e.key in this.sides) this.send({ type: 'mods', mods: modifiers(e) });
    });
    this.on(input, 'keyup', e => {
      held(e);
      if (e.isComposing || e.keyCode === 229) return;
      if (down.delete(e.code)) this.send(event(e, 'up'));
      if (e.key in this.sides) this.send({ type: 'mods', mods: modifiers(e) });
    });

    // Text that no single key makes: from input methods, dictation or the
    // emoji picker.
    let composing = false;
    this.on(input, 'compositionstart', () => { composing = true; });
    this.on(input, 'compositionupdate', e => this.send({ type: 'preedit', text: e.data }));
    this.on(input, 'compositionend', e => {
      composing = false;
      this.send({ type: 'preedit', text: '' });
      if (e.data) this.send({ type: 'text', text: e.data });
      input.value = '';
    });
    this.on(input, 'input', e => {
      if (composing || e.isComposing) return;
      if (input.value && e.inputType !== 'insertFromComposition') this.send({ type: 'text', text: input.value });
      input.value = '';
    });
    // From the menu of the application.
    this.on(input, 'copy', e => { e.preventDefault(); this.command('copy'); });
    this.on(input, 'cut', e => { e.preventDefault(); this.command('copy'); });
    this.on(input, 'paste', e => {
      e.preventDefault();
      this.send({ type: 'paste', text: e.clipboardData.getData('text/plain') });
    });
  }

  listenMouse() {
    const element = this.element;
    const event = (e, action, button = -1) => {
      const r = element.getBoundingClientRect();
      return { type: 'mouse', action, button, mx: e.clientX - r.left, my: e.clientY - r.top, mods: modifiers(e), clicks: e.detail };
    };
    let held = -1;
    this.on(element, 'mousedown', e => {
      e.preventDefault();
      this.focus();
      if (held >= 0) return;
      const button = mac && e.button === 0 && e.ctrlKey ? 2 : e.button;
      held = button;
      this.send(event(e, 'down', button));
    });
    this.on(window, 'mousemove', e => {
      if (held >= 0) {
        if (e.buttons === 0) { // it went up outside of the window
          this.send(event(e, 'up', held));
          held = -1;
          return;
        }
        this.send(event(e, 'move', held));
      } else if (element.contains(e.target)) {
        this.inside = true;
        this.send(event(e, 'move'));
      } else if (this.inside) {
        this.inside = false;
        this.send(event(e, 'leave'));
      }
    });
    this.on(window, 'mouseup', e => {
      if (held < 0) return;
      this.send(event(e, 'up', held));
      held = -1;
    });
    this.on(document.documentElement, 'mouseleave', e => {
      if (held < 0 && this.inside) {
        this.inside = false;
        this.send(event(e, 'leave'));
      }
    });
    this.on(element, 'contextmenu', e => e.preventDefault());
    this.on(element, 'auxclick', e => e.preventDefault());
    this.on(element, 'wheel', e => {
      e.preventDefault();
      if (e.ctrlKey && !mac) {
        this.command('zoom', { dir: e.deltaY < 0 ? 1 : -1 });
        return;
      }
      const r = element.getBoundingClientRect();
      let dx = e.deltaX, dy = e.deltaY, lines = e.deltaMode === 1;
      // A wheel with steps, other than one of a touchpad.
      if (!mac && e.deltaMode === 0 && e.wheelDeltaY && e.wheelDeltaY % 120 === 0) {
        dy = -e.wheelDeltaY / 40;
        lines = true;
      }
      if (e.shiftKey && !mac && dy === 0) dy = dx;
      this.send({ type: 'wheel', dx, dy, lines, mx: e.clientX - r.left, my: e.clientY - r.top, mods: modifiers(e) });
    }, { passive: false });
  }
}
