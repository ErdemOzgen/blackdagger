import { element } from './workspace.js'

const ANSI_16 = [
  '#1b1b1b', '#f28b82', '#8ed6a3', '#ffcf82',
  '#8ab4f8', '#d7aefb', '#78d9ec', '#dedede',
  '#6e6e6e', '#ff9e96', '#a8e6b8', '#ffe0a3',
  '#aecbfa', '#e8c5ff', '#9eeaf9', '#ffffff',
]

function color256(n) {
  if (n < 0 || n > 255) return null
  if (n < 16) return ANSI_16[n]
  if (n < 232) {
    const i = n - 16
    const b = i % 6
    const g = Math.floor(i / 6) % 6
    const r = Math.floor(i / 36)
    const ch = (v) => (v === 0 ? 0 : 55 + v * 40)
    return `rgb(${ch(r)},${ch(g)},${ch(b)})`
  }
  const v = 8 + (n - 232) * 10
  return `rgb(${v},${v},${v})`
}

function defaultAttr() {
  return { fg: '', bg: '', bold: false, dim: false, italic: false, underline: false, inverse: false }
}

function attrKey(a) {
  return `${a.fg}|${a.bg}|${a.bold ? 1 : 0}${a.dim ? 1 : 0}${a.italic ? 1 : 0}${a.underline ? 1 : 0}${a.inverse ? 1 : 0}`
}

function makeRow(cols) {
  const row = new Array(cols)
  for (let i = 0; i < cols; i++) row[i] = { ch: ' ', a: null }
  return row
}

// Self-contained VT100 / ANSI / xterm-256color screen buffer emulator (zero CDN dependencies).
class TerminalEmulator {
  constructor(cols, rows, onWriteBack, onTitle) {
    this.cols = cols
    this.rows = rows
    this.onWriteBack = onWriteBack
    this.onTitle = onTitle
    this.maxScrollback = 1500
    this.scrollback = []
    this.mainGrid = this.makeGrid(cols, rows)
    this.altGrid = this.makeGrid(cols, rows)
    this.inAlt = false
    this.grid = this.mainGrid
    this.cx = 0
    this.cy = 0
    this.savedMain = { cx: 0, cy: 0, attr: defaultAttr() }
    this.savedAlt = { cx: 0, cy: 0, attr: defaultAttr() }
    this.attr = defaultAttr()
    this.scrollTop = 0
    this.scrollBottom = rows - 1
    this.cursorVisible = true
    this.appCursorKeys = false
    this.bracketedPaste = false
    this.wrapPending = false
    this.state = 'ground'
    this.csiBuf = ''
    this.oscBuf = ''
    this.oscEsc = false
  }

  makeGrid(cols, rows) {
    const g = new Array(rows)
    for (let r = 0; r < rows; r++) g[r] = makeRow(cols)
    return g
  }

  reset() {
    this.inAlt = false
    this.mainGrid = this.makeGrid(this.cols, this.rows)
    this.altGrid = this.makeGrid(this.cols, this.rows)
    this.grid = this.mainGrid
    this.scrollback = []
    this.cx = 0
    this.cy = 0
    this.attr = defaultAttr()
    this.scrollTop = 0
    this.scrollBottom = this.rows - 1
    this.cursorVisible = true
    this.appCursorKeys = false
    this.bracketedPaste = false
    this.wrapPending = false
    this.state = 'ground'
  }

  resize(cols, rows) {
    if (cols === this.cols && rows === this.rows) return
    const resizeGrid = (old) => {
      const next = this.makeGrid(cols, rows)
      const copyR = Math.min(old.length, rows)
      for (let r = 0; r < copyR; r++) {
        const copyC = Math.min(old[r].length, cols)
        for (let c = 0; c < copyC; c++) next[r][c] = old[r][c]
      }
      return next
    }
    this.mainGrid = resizeGrid(this.mainGrid)
    this.altGrid = resizeGrid(this.altGrid)
    this.grid = this.inAlt ? this.altGrid : this.mainGrid
    this.cols = cols
    this.rows = rows
    this.scrollTop = 0
    this.scrollBottom = rows - 1
    this.cx = Math.min(this.cx, cols - 1)
    this.cy = Math.min(this.cy, rows - 1)
    this.wrapPending = false
  }

  cloneAttr() {
    const a = this.attr
    if (!a.fg && !a.bg && !a.bold && !a.dim && !a.italic && !a.underline && !a.inverse) return null
    return { ...a }
  }

  scrollUp(n = 1, top = this.scrollTop, bottom = this.scrollBottom) {
    for (let k = 0; k < n; k++) {
      const removed = this.grid.splice(top, 1)[0]
      if (!this.inAlt && top === 0 && bottom === this.rows - 1 && removed) {
        this.scrollback.push(removed)
        if (this.scrollback.length > this.maxScrollback) this.scrollback.shift()
      }
      this.grid.splice(bottom, 0, makeRow(this.cols))
    }
  }

  scrollDown(n = 1, top = this.scrollTop, bottom = this.scrollBottom) {
    for (let k = 0; k < n; k++) {
      this.grid.splice(bottom, 1)
      this.grid.splice(top, 0, makeRow(this.cols))
    }
  }

  lineFeed() {
    this.wrapPending = false
    if (this.cy === this.scrollBottom) {
      this.scrollUp(1)
    } else if (this.cy < this.rows - 1) {
      this.cy++
    }
  }

  reverseIndex() {
    this.wrapPending = false
    if (this.cy === this.scrollTop) {
      this.scrollDown(1)
    } else if (this.cy > 0) {
      this.cy--
    }
  }

  putChar(ch) {
    if (this.wrapPending) {
      this.wrapPending = false
      this.cx = 0
      this.lineFeed()
    }
    if (this.cy >= 0 && this.cy < this.rows && this.cx >= 0 && this.cx < this.cols) {
      this.grid[this.cy][this.cx] = { ch, a: this.cloneAttr() }
    }
    if (this.cx >= this.cols - 1) {
      this.wrapPending = true
    } else {
      this.cx++
    }
  }

  write(text) {
    for (let i = 0; i < text.length; i++) {
      const ch = text[i]
      const code = text.charCodeAt(i)
      if (this.state === 'ground') {
        if (code === 0x1b) {
          this.state = 'esc'
        } else if (code === 0x0d) {
          this.cx = 0
          this.wrapPending = false
        } else if (code === 0x0a || code === 0x0b || code === 0x0c) {
          this.lineFeed()
        } else if (code === 0x08) {
          this.wrapPending = false
          if (this.cx > 0) this.cx--
        } else if (code === 0x09) {
          this.wrapPending = false
          this.cx = Math.min(this.cols - 1, (Math.floor(this.cx / 8) + 1) * 8)
        } else if (code === 0x07 || code < 0x20 || code === 0x7f) {
          // Ignore BEL and other C0 control codes
        } else {
          // Handle surrogate pairs so emoji/astral glyphs stay intact.
          if (code >= 0xd800 && code <= 0xdbff && i + 1 < text.length) {
            this.putChar(ch + text[i + 1])
            i++
          } else {
            this.putChar(ch)
          }
        }
      } else if (this.state === 'esc') {
        if (ch === '[') {
          this.state = 'csi'
          this.csiBuf = ''
        } else if (ch === ']') {
          this.state = 'osc'
          this.oscBuf = ''
          this.oscEsc = false
        } else if (ch === '(' || ch === ')' || ch === '*' || ch === '+') {
          this.state = 'charset'
        } else if (ch === 'P' || ch === '_' || ch === '^') {
          this.state = 'dcs'
          this.oscEsc = false
        } else {
          this.handleEsc(ch)
          this.state = 'ground'
        }
      } else if (this.state === 'charset') {
        this.state = 'ground'
      } else if (this.state === 'csi') {
        if (code >= 0x40 && code <= 0x7e) {
          this.handleCSI(this.csiBuf, ch)
          this.state = 'ground'
        } else if (this.csiBuf.length < 128) {
          this.csiBuf += ch
        } else {
          this.state = 'ground'
        }
      } else if (this.state === 'osc') {
        if (code === 0x07) {
          this.handleOSC(this.oscBuf)
          this.state = 'ground'
        } else if (this.oscEsc && ch === '\\') {
          this.handleOSC(this.oscBuf.slice(0, -1))
          this.state = 'ground'
        } else {
          this.oscEsc = code === 0x1b
          if (this.oscBuf.length < 512) this.oscBuf += ch
        }
      } else if (this.state === 'dcs') {
        if (this.oscEsc && ch === '\\') {
          this.state = 'ground'
        } else {
          this.oscEsc = code === 0x1b
        }
      }
    }
  }

  handleEsc(ch) {
    if (ch === '7') {
      const target = this.inAlt ? this.savedAlt : this.savedMain
      target.cx = this.cx
      target.cy = this.cy
      target.attr = { ...this.attr }
    } else if (ch === '8') {
      const src = this.inAlt ? this.savedAlt : this.savedMain
      this.cx = Math.min(src.cx, this.cols - 1)
      this.cy = Math.min(src.cy, this.rows - 1)
      this.attr = { ...src.attr }
      this.wrapPending = false
    } else if (ch === 'D') {
      this.lineFeed()
    } else if (ch === 'E') {
      this.cx = 0
      this.lineFeed()
    } else if (ch === 'M') {
      this.reverseIndex()
    } else if (ch === 'c') {
      this.reset()
    }
  }

  handleOSC(buf) {
    const semi = buf.indexOf(';')
    if (semi < 0) return
    const cmd = buf.slice(0, semi)
    if ((cmd === '0' || cmd === '2') && this.onTitle) {
      this.onTitle(buf.slice(semi + 1).slice(0, 120))
    }
  }

  handleCSI(raw, final) {
    const priv = raw.startsWith('?')
    const body = priv ? raw.slice(1) : raw.replace(/^[><=!]/, '')
    const parts = body === '' ? [] : body.split(';').map((p) => (p === '' ? 0 : Number.parseInt(p, 10) || 0))
    const p1 = (def = 1) => (parts[0] ? parts[0] : def)
    const p2 = (def = 1) => (parts[1] ? parts[1] : def)

    if (priv) {
      if (final === 'h' || final === 'l') {
        const on = final === 'h'
        for (const mode of parts) {
          if (mode === 25) this.cursorVisible = on
          else if (mode === 1) this.appCursorKeys = on
          else if (mode === 2004) this.bracketedPaste = on
          else if (mode === 1049 || mode === 47 || mode === 1047) {
            if (on && !this.inAlt) {
              this.savedMain = { cx: this.cx, cy: this.cy, attr: { ...this.attr } }
              this.inAlt = true
              this.altGrid = this.makeGrid(this.cols, this.rows)
              this.grid = this.altGrid
              this.cx = 0
              this.cy = 0
              this.scrollTop = 0
              this.scrollBottom = this.rows - 1
              this.wrapPending = false
            } else if (!on && this.inAlt) {
              this.inAlt = false
              this.grid = this.mainGrid
              this.cx = Math.min(this.savedMain.cx, this.cols - 1)
              this.cy = Math.min(this.savedMain.cy, this.rows - 1)
              this.attr = { ...this.savedMain.attr }
              this.scrollTop = 0
              this.scrollBottom = this.rows - 1
              this.wrapPending = false
            }
          }
        }
      }
      return
    }

    switch (final) {
      case 'A':
        this.wrapPending = false
        this.cy = Math.max(this.scrollTop, this.cy - p1())
        break
      case 'B':
        this.wrapPending = false
        this.cy = Math.min(this.scrollBottom, this.cy + p1())
        break
      case 'C':
        this.wrapPending = false
        this.cx = Math.min(this.cols - 1, this.cx + p1())
        break
      case 'D':
        this.wrapPending = false
        this.cx = Math.max(0, this.cx - p1())
        break
      case 'E':
        this.wrapPending = false
        this.cx = 0
        this.cy = Math.min(this.scrollBottom, this.cy + p1())
        break
      case 'F':
        this.wrapPending = false
        this.cx = 0
        this.cy = Math.max(this.scrollTop, this.cy - p1())
        break
      case 'G':
      case '`':
        this.wrapPending = false
        this.cx = Math.max(0, Math.min(this.cols - 1, p1() - 1))
        break
      case 'd':
        this.wrapPending = false
        this.cy = Math.max(0, Math.min(this.rows - 1, p1() - 1))
        break
      case 'H':
      case 'f':
        this.wrapPending = false
        this.cy = Math.max(0, Math.min(this.rows - 1, p1() - 1))
        this.cx = Math.max(0, Math.min(this.cols - 1, p2() - 1))
        break
      case 'J': {
        const mode = parts[0] || 0
        if (mode === 0) {
          for (let c = this.cx; c < this.cols; c++) this.grid[this.cy][c] = { ch: ' ', a: null }
          for (let r = this.cy + 1; r < this.rows; r++) this.grid[r] = makeRow(this.cols)
        } else if (mode === 1) {
          for (let r = 0; r < this.cy; r++) this.grid[r] = makeRow(this.cols)
          for (let c = 0; c <= this.cx; c++) this.grid[this.cy][c] = { ch: ' ', a: null }
        } else if (mode === 2 || mode === 3) {
          for (let r = 0; r < this.rows; r++) this.grid[r] = makeRow(this.cols)
          if (mode === 3 && !this.inAlt) this.scrollback = []
        }
        break
      }
      case 'K': {
        const mode = parts[0] || 0
        const row = this.grid[this.cy]
        if (mode === 0) {
          for (let c = this.cx; c < this.cols; c++) row[c] = { ch: ' ', a: null }
        } else if (mode === 1) {
          for (let c = 0; c <= this.cx; c++) row[c] = { ch: ' ', a: null }
        } else if (mode === 2) {
          this.grid[this.cy] = makeRow(this.cols)
        }
        break
      }
      case 'X': {
        const n = p1()
        const row = this.grid[this.cy]
        for (let c = this.cx; c < Math.min(this.cols, this.cx + n); c++) row[c] = { ch: ' ', a: null }
        break
      }
      case 'P': {
        const n = Math.min(p1(), this.cols - this.cx)
        const row = this.grid[this.cy]
        row.splice(this.cx, n)
        while (row.length < this.cols) row.push({ ch: ' ', a: null })
        break
      }
      case '@': {
        const n = Math.min(p1(), this.cols - this.cx)
        const row = this.grid[this.cy]
        for (let k = 0; k < n; k++) row.splice(this.cx, 0, { ch: ' ', a: null })
        row.length = this.cols
        break
      }
      case 'L':
        if (this.cy >= this.scrollTop && this.cy <= this.scrollBottom) {
          this.scrollDown(Math.min(p1(), this.scrollBottom - this.cy + 1), this.cy, this.scrollBottom)
        }
        break
      case 'M':
        if (this.cy >= this.scrollTop && this.cy <= this.scrollBottom) {
          this.scrollUp(Math.min(p1(), this.scrollBottom - this.cy + 1), this.cy, this.scrollBottom)
        }
        break
      case 'S':
        this.scrollUp(Math.min(p1(), this.rows))
        break
      case 'T':
        this.scrollDown(Math.min(p1(), this.rows))
        break
      case 'r': {
        const top = Math.max(0, p1(1) - 1)
        const bot = Math.min(this.rows - 1, (parts[1] ? parts[1] : this.rows) - 1)
        if (top < bot) {
          this.scrollTop = top
          this.scrollBottom = bot
        } else {
          this.scrollTop = 0
          this.scrollBottom = this.rows - 1
        }
        this.cx = 0
        this.cy = 0
        this.wrapPending = false
        break
      }
      case 's':
        this.handleEsc('7')
        break
      case 'u':
        this.handleEsc('8')
        break
      case 'n':
        if (parts[0] === 6 && this.onWriteBack) {
          this.onWriteBack(`\x1b[${this.cy + 1};${this.cx + 1}R`)
        }
        break
      case 'm':
        this.applySGR(parts.length ? parts : [0])
        break
    }
  }

  applySGR(codes) {
    for (let i = 0; i < codes.length; i++) {
      const c = codes[i]
      if (c === 0) this.attr = defaultAttr()
      else if (c === 1) this.attr.bold = true
      else if (c === 2) this.attr.dim = true
      else if (c === 3) this.attr.italic = true
      else if (c === 4) this.attr.underline = true
      else if (c === 7) this.attr.inverse = true
      else if (c === 22) { this.attr.bold = false; this.attr.dim = false }
      else if (c === 23) this.attr.italic = false
      else if (c === 24) this.attr.underline = false
      else if (c === 27) this.attr.inverse = false
      else if (c >= 30 && c <= 37) this.attr.fg = ANSI_16[c - 30]
      else if (c === 39) this.attr.fg = ''
      else if (c >= 40 && c <= 47) this.attr.bg = ANSI_16[c - 40]
      else if (c === 49) this.attr.bg = ''
      else if (c >= 90 && c <= 97) this.attr.fg = ANSI_16[c - 90 + 8]
      else if (c >= 100 && c <= 107) this.attr.bg = ANSI_16[c - 100 + 8]
      else if ((c === 38 || c === 48) && i + 1 < codes.length) {
        const isFg = c === 38
        const mode = codes[i + 1]
        if (mode === 5 && i + 2 < codes.length) {
          const col = color256(codes[i + 2]) || ''
          if (isFg) this.attr.fg = col
          else this.attr.bg = col
          i += 2
        } else if (mode === 2 && i + 4 < codes.length) {
          const col = `rgb(${codes[i + 2]},${codes[i + 3]},${codes[i + 4]})`
          if (isFg) this.attr.fg = col
          else this.attr.bg = col
          i += 4
        }
      }
    }
  }

  plainText() {
    const lines = []
    if (!this.inAlt) {
      for (const r of this.scrollback) lines.push(r.map((c) => c.ch).join('').replace(/\s+$/, ''))
    }
    for (const r of this.grid) lines.push(r.map((c) => c.ch).join('').replace(/\s+$/, ''))
    while (lines.length && lines[lines.length - 1] === '') lines.pop()
    return lines.join('\n')
  }
}

function renderRowToNode(row, cursorCol) {
  const line = document.createElement('div')
  line.className = 'gt-sh-row'
  let runText = ''
  let runStyle = ''
  let runAttr = null
  const flush = () => {
    if (!runText) return
    if (!runAttr) {
      line.append(document.createTextNode(runText))
    } else {
      const span = document.createElement('span')
      span.textContent = runText
      if (runAttr.inverse) {
        span.style.color = runAttr.bg || '#141414'
        span.style.background = runAttr.fg || '#ededed'
      } else {
        if (runAttr.fg) span.style.color = runAttr.fg
        if (runAttr.bg) span.style.background = runAttr.bg
      }
      if (runAttr.bold) span.style.fontWeight = '700'
      if (runAttr.dim) span.style.opacity = '0.68'
      if (runAttr.italic) span.style.fontStyle = 'italic'
      if (runAttr.underline) span.style.textDecoration = 'underline'
      line.append(span)
    }
    runText = ''
    runStyle = ''
    runAttr = null
  }
  // Trim trailing blank unstyled cells after cursor so DOM stays compact.
  let last = row.length - 1
  while (last > cursorCol && row[last].ch === ' ' && !row[last].a) last--
  if (last < 0 && cursorCol < 0) {
    line.textContent = ' '
    return line
  }
  const end = Math.max(last, cursorCol)
  for (let c = 0; c <= end && c < row.length; c++) {
    const cell = row[c]
    if (c === cursorCol) {
      flush()
      const cur = document.createElement('span')
      cur.className = 'gt-sh-cursor'
      cur.textContent = cell.ch || ' '
      line.append(cur)
      continue
    }
    const key = cell.a ? attrKey(cell.a) : ''
    if (key !== runStyle) {
      flush()
      runStyle = key
      runAttr = cell.a
    }
    runText += cell.ch || ' '
  }
  flush()
  return line
}

function encodeSpecialKey(e, appCursor) {
  if (e.metaKey) return null
  if (e.ctrlKey && !e.altKey) {
    const k = e.key.toLowerCase()
    if (k === 'c' && window.getSelection()?.toString()) return null // allow copy
    if (k === 'v') return null // allow paste
    if (k.length === 1 && k >= 'a' && k <= 'z') {
      return String.fromCharCode(k.charCodeAt(0) - 96)
    }
    if (k === '[' || k === '3') return '\x1b'
    if (k === '\\' || k === '4') return '\x1c'
    if (k === ']' || k === '5') return '\x1d'
    if (k === '^' || k === '6') return '\x1e'
    if (k === '_' || k === '7') return '\x1f'
    if (k === ' ') return '\x00'
    return null
  }
  const pfx = appCursor ? '\x1bO' : '\x1b['
  switch (e.key) {
    case 'Enter': return '\r'
    case 'Backspace': return '\x7f'
    case 'Tab': return e.shiftKey ? '\x1b[Z' : '\t'
    case 'Escape': return '\x1b'
    case 'ArrowUp': return pfx + 'A'
    case 'ArrowDown': return pfx + 'B'
    case 'ArrowRight': return pfx + 'C'
    case 'ArrowLeft': return pfx + 'D'
    case 'Home': return '\x1b[H'
    case 'End': return '\x1b[F'
    case 'Insert': return '\x1b[2~'
    case 'Delete': return '\x1b[3~'
    case 'PageUp': return '\x1b[5~'
    case 'PageDown': return '\x1b[6~'
    case 'F1': return '\x1bOP'
    case 'F2': return '\x1bOQ'
    case 'F3': return '\x1bOR'
    case 'F4': return '\x1bOS'
    case 'F5': return '\x1b[15~'
    case 'F6': return '\x1b[17~'
    case 'F7': return '\x1b[18~'
    case 'F8': return '\x1b[19~'
    case 'F9': return '\x1b[20~'
    case 'F10': return '\x1b[21~'
    case 'F11': return '\x1b[23~'
    case 'F12': return '\x1b[24~'
  }
  if (e.altKey && e.key.length === 1) return '\x1b' + e.key
  return null
}

function base64ToBytes(b64) {
  const bin = atob(b64)
  const arr = new Uint8Array(bin.length)
  for (let i = 0; i < bin.length; i++) arr[i] = bin.charCodeAt(i)
  return arr
}

function bytesToBase64(str) {
  const bytes = new TextEncoder().encode(str)
  let bin = ''
  for (let i = 0; i < bytes.length; i++) bin += String.fromCharCode(bytes[i])
  return btoa(bin)
}

export function mountHostShell(container, options = {}) {
  container.replaceChildren()
  const toolbar = element('div', 'gt-sh-bar')
  const stateTag = element('strong', 'gt-sh-state', 'Connecting')
  stateTag.dataset.state = 'Connecting'
  const meta = element('span', 'gt-sh-meta', 'Admin PTY')
  const titleEl = element('span', 'gt-sh-title', '')
  const actions = element('div', 'gt-sh-actions')

  const makeBtn = (label, fn) => {
    const b = element('button', '', label)
    b.type = 'button'
    b.onclick = fn
    return b
  }

  const screen = element('div', 'gt-sh-screen')
  screen.tabIndex = 0
  screen.setAttribute('role', 'region')
  screen.setAttribute('aria-label', 'Interactive host shell')
  const viewport = element('div', 'gt-sh-viewport')
  const inputProxy = document.createElement('textarea')
  inputProxy.className = 'gt-sh-input'
  inputProxy.setAttribute('aria-label', 'Host shell input')
  inputProxy.setAttribute('autocomplete', 'off')
  inputProxy.setAttribute('autocorrect', 'off')
  inputProxy.setAttribute('autocapitalize', 'off')
  inputProxy.setAttribute('spellcheck', 'false')

  const probe = element('span', 'gt-sh-probe', 'MMMMMMMMMM')
  screen.append(viewport, inputProxy, probe)

  let ws = null
  let shellId = ''
  let shellName = ''
  let cols = 100
  let rows = 28
  let dirty = false
  let rafId = 0
  let disposed = false
  let decoder = new TextDecoder('utf-8')
  let pingTimer = 0
  let resizeTimer = 0
  let composing = false

  function sendInput(str) {
    if (!ws || ws.readyState !== WebSocket.OPEN || !str) return
    ws.send(JSON.stringify({ type: 'input', encoding: 'base64', data: bytesToBase64(str) }))
  }

  const emu = new TerminalEmulator(
    cols,
    rows,
    (reply) => sendInput(reply),
    (t) => { titleEl.textContent = t },
  )

  function setStatus(name, detail) {
    stateTag.textContent = name
    stateTag.dataset.state = name
    if (detail !== undefined) meta.textContent = detail
  }

  function scheduleRender() {
    if (dirty || disposed) return
    dirty = true
    rafId = requestAnimationFrame(() => {
      dirty = false
      if (disposed) return
      const atBottom = screen.scrollHeight - screen.scrollTop - screen.clientHeight < 36
      const frag = document.createDocumentFragment()
      if (!emu.inAlt) {
        for (const r of emu.scrollback) frag.append(renderRowToNode(r, -1))
      }
      for (let r = 0; r < emu.rows; r++) {
        const curCol = emu.cursorVisible && r === emu.cy ? emu.cx : -1
        frag.append(renderRowToNode(emu.grid[r], curCol))
      }
      viewport.replaceChildren(frag)
      if (atBottom) screen.scrollTop = screen.scrollHeight
    })
  }

  function measureSize() {
    const rect = screen.getBoundingClientRect()
    const pr = probe.getBoundingClientRect()
    const charW = pr.width > 0 ? pr.width / 10 : 8.4
    const charH = pr.height > 0 ? pr.height : 19
    if (rect.width < 120 || rect.height < 80) return { cols, rows }
    const nextCols = Math.max(20, Math.min(260, Math.floor((rect.width - 28) / charW)))
    const nextRows = Math.max(6, Math.min(100, Math.floor((rect.height - 22) / charH)))
    return { cols: nextCols, rows: nextRows }
  }

  function applyResize() {
    const next = measureSize()
    if (next.cols === cols && next.rows === rows) return
    cols = next.cols
    rows = next.rows
    emu.resize(cols, rows)
    if (shellName) meta.textContent = `${shellName} · ${cols}×${rows}`
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({ type: 'resize', cols, rows }))
    }
    scheduleRender()
  }

  async function connect() {
    disconnect(false)
    if (disposed) return
    const measured = measureSize()
    cols = measured.cols
    rows = measured.rows
    emu.resize(cols, rows)
    decoder = new TextDecoder('utf-8')
    setStatus('Connecting', `${cols}×${rows}`)
    titleEl.textContent = ''
    try {
      const res = await fetch('api/v2/admin/shell/ticket', {
        method: 'POST',
        mode: 'same-origin',
        credentials: 'same-origin',
        redirect: 'error',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json' },
        body: '{}',
        signal: AbortSignal.timeout(5000),
      })
      if (!res.ok) {
        setStatus('Unavailable', 'Host shell disabled or admin session required')
        emu.write('\r\n\x1b[33m[Host shell unavailable: enable in Connections → Workspace configuration or sign in as Admin]\x1b[0m\r\n')
        scheduleRender()
        return
      }
      const data = await res.json()
      if (disposed) return
      const wsURL = new URL(
        `api/v2/admin/shell/ws?ticket=${encodeURIComponent(data.ticket)}&cols=${cols}&rows=${rows}`,
        location.href,
      )
      wsURL.protocol = location.protocol === 'https:' ? 'wss:' : 'ws:'
      const sock = new WebSocket(wsURL.href)
      ws = sock
      sock.onmessage = (ev) => {
        if (ws !== sock || disposed) return
        let msg
        try { msg = JSON.parse(ev.data) } catch { return }
        if (msg.type === 'ready') {
          shellId = msg.id || ''
          shellName = msg.shell || 'shell'
          setStatus('Live', `${shellName} · ${msg.cols || cols}×${msg.rows || rows} · ${shellId}`)
          focusInput()
        } else if (msg.type === 'output' && msg.data) {
          const text = decoder.decode(base64ToBytes(msg.data), { stream: true })
          emu.write(text)
          scheduleRender()
        } else if (msg.type === 'exit') {
          const reason = msg.reason === 'exited' ? `Exited (${msg.code ?? 0})` : (msg.reason || 'Closed')
          setStatus('Disconnected', reason)
          emu.write(`\r\n\x1b[90m[Shell closed: ${reason}]\x1b[0m\r\n`)
          scheduleRender()
        } else if (msg.type === 'error') {
          setStatus('Unavailable', msg.message || 'Shell error')
          emu.write(`\r\n\x1b[31m[${msg.message || 'Host shell error'}]\x1b[0m\r\n`)
          scheduleRender()
        }
      }
      sock.onclose = () => {
        if (ws !== sock) return
        ws = null
        clearInterval(pingTimer)
        if (stateTag.dataset.state === 'Live' || stateTag.dataset.state === 'Connecting') {
          setStatus('Disconnected', 'Connection closed')
        }
      }
      sock.onerror = () => {
        if (ws !== sock) return
        setStatus('Disconnected', 'WebSocket error')
      }
      pingTimer = setInterval(() => {
        if (ws === sock && sock.readyState === WebSocket.OPEN) {
          sock.send(JSON.stringify({ type: 'ping' }))
        }
      }, 25000)
    } catch {
      if (!disposed) {
        setStatus('Disconnected', 'Could not request shell ticket')
      }
    }
  }

  function disconnect(notifyServer = true) {
    clearInterval(pingTimer)
    const cur = ws
    ws = null
    if (cur) {
      try { cur.close() } catch {}
    }
    if (notifyServer && shellId) {
      const target = shellId
      shellId = ''
      fetch('api/v2/admin/shells/terminate', {
        method: 'POST',
        mode: 'same-origin',
        credentials: 'same-origin',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ shellId: target }),
      }).catch(() => {})
    }
  }

  function focusInput() {
    if (!disposed && container.offsetParent !== null) {
      inputProxy.focus({ preventScroll: true })
    }
  }

  const reconnectBtn = makeBtn('Reconnect', () => {
    emu.reset()
    scheduleRender()
    connect()
  })
  const ctrlCBtn = makeBtn('Ctrl+C', () => {
    sendInput('\x03')
    focusInput()
  })
  const clearBtn = makeBtn('Clear', () => {
    emu.scrollback = []
    sendInput('\x0c')
    scheduleRender()
    focusInput()
  })
  const copyBtn = makeBtn('Copy', async () => {
    const sel = window.getSelection()?.toString()
    const text = sel || emu.plainText()
    try {
      await navigator.clipboard.writeText(text)
      copyBtn.textContent = 'Copied'
      setTimeout(() => { copyBtn.textContent = 'Copy' }, 1200)
    } catch {}
    focusInput()
  })
  const killBtn = makeBtn('Terminate', () => {
    disconnect(true)
    setStatus('Disconnected', 'Terminated')
  })

  actions.append(ctrlCBtn, clearBtn, copyBtn, reconnectBtn, killBtn)
  toolbar.append(stateTag, meta, titleEl, actions)
  container.append(toolbar, screen)

  screen.addEventListener('mousedown', (e) => {
    if (e.detail >= 2) return // allow double/triple click word/line selection
    setTimeout(() => {
      if (!window.getSelection()?.toString()) focusInput()
    }, 0)
  })

  inputProxy.addEventListener('focus', () => screen.classList.add('focused'))
  inputProxy.addEventListener('blur', () => screen.classList.remove('focused'))
  inputProxy.addEventListener('compositionstart', () => { composing = true })
  inputProxy.addEventListener('compositionend', (e) => {
    composing = false
    if (e.data) sendInput(e.data)
    inputProxy.value = ''
  })
  inputProxy.addEventListener('input', () => {
    if (composing) return
    const val = inputProxy.value
    inputProxy.value = ''
    if (val) sendInput(val.replace(/\r?\n/g, '\r'))
  })
  inputProxy.addEventListener('keydown', (e) => {
    if (composing) return
    const seq = encodeSpecialKey(e, emu.appCursorKeys)
    if (seq !== null) {
      e.preventDefault()
      e.stopPropagation()
      sendInput(seq)
    }
  })
  inputProxy.addEventListener('paste', (e) => {
    const text = e.clipboardData?.getData('text')
    if (!text) return
    e.preventDefault()
    const normalized = text.replace(/\r\n/g, '\r').replace(/\n/g, '\r')
    if (emu.bracketedPaste) sendInput('\x1b[200~' + normalized + '\x1b[201~')
    else sendInput(normalized)
  })

  const ro = new ResizeObserver(() => {
    clearTimeout(resizeTimer)
    resizeTimer = setTimeout(applyResize, 80)
  })
  ro.observe(screen)

  scheduleRender()
  connect()

  return {
    focus: focusInput,
    isFocused: () => document.activeElement === inputProxy || document.activeElement === screen,
    resize: applyResize,
    dispose: () => {
      disposed = true
      clearTimeout(resizeTimer)
      clearInterval(pingTimer)
      cancelAnimationFrame(rafId)
      ro.disconnect()
      disconnect(true)
    },
  }
}
