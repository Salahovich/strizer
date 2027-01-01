// Captures crisp 2x dark-mode PNG plates of Strizer's live sample UI for the Bloodshot promo film.
import { spawn } from 'node:child_process'
import { once } from 'node:events'
import { copyFileSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { createServer } from 'node:http'
import { constants, setPriority } from 'node:os'
import { extname, join } from 'node:path'

const EDGE = 'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe'
const DIST = 'E:/personal/products/strizer/frontend/dist'
const OUT = 'E:/personal/tools/bloodshot/target/strizer-art'
const FONTS_SRC = 'E:/personal/tools/bloodshot/target/watchbit-art'
const PROFILE = 'E:/personal/tools/bloodshot/target/strizer-edge-profile'
const TYPES = { '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml', '.woff2': 'font/woff2' }
const sleep = (ms) => new Promise((done) => setTimeout(done, ms))

mkdirSync(OUT, { recursive: true })
for (const f of ['film-medium.ttf', 'film-semibold.ttf', 'film-bold.ttf']) {
  copyFileSync(join(FONTS_SRC, f), join(OUT, f))
}

const server = createServer((req, res) => {
  const { pathname } = new URL(req.url, 'http://strizer')
  const file = join(DIST, pathname === '/' ? 'index.html' : pathname)
  let bytes
  try {
    bytes = readFileSync(file)
  } catch {
    res.writeHead(404).end()
    return
  }
  res.writeHead(200, { 'content-type': TYPES[extname(file)] ?? 'application/octet-stream' }).end(bytes)
})
await once(server.listen(0, '127.0.0.1'), 'listening')
const base = `http://127.0.0.1:${server.address().port}/`

mkdirSync(PROFILE, { recursive: true })
const edge = spawn(EDGE, [
  '--headless=new', '--disable-gpu', '--remote-debugging-port=0', `--user-data-dir=${PROFILE}`,
  '--hide-scrollbars', '--no-first-run', '--disable-extensions', '--disable-background-networking',
  '--disable-sync', '--mute-audio', '--force-device-scale-factor=2', '--force-color-profile=srgb', '--lang=en', 'about:blank',
], { stdio: ['ignore', 'ignore', 'pipe'] })
setPriority(edge.pid, constants.priority.PRIORITY_LOW)
let port
edge.stderr.on('data', (t) => (port ??= /ws:\/\/127\.0\.0\.1:(\d+)/.exec(t)?.[1]))
for (let i = 0; i < 100 && !port; i++) await sleep(100)
if (!port) throw new Error('Edge CDP failed to start')

async function openTab(url, { width = 1120, height = 704, clear = false, before = '' } = {}) {
  const tab = await (await fetch(`http://127.0.0.1:${port}/json/new?about:blank`, { method: 'PUT' })).json()
  const ws = new WebSocket(tab.webSocketDebuggerUrl)
  await once(ws, 'open')
  let id = 0
  const wait = new Map()
  ws.onmessage = ({ data }) => {
    const msg = JSON.parse(data)
    if (msg.method === 'Runtime.exceptionThrown') console.error('PAGE ERR:', msg.params.exceptionDetails.exception?.description ?? msg.params)
    if (!msg.id) return
    const p = wait.get(msg.id)
    wait.delete(msg.id)
    msg.error ? p.fail(new Error(msg.error.message)) : p.done(msg.result)
  }
  const send = (method, params = {}) => new Promise((done, fail) => (wait.set(++id, { done, fail }), ws.send(JSON.stringify({ id, method, params }))))
  const run = async (expr) => {
    const r = await send('Runtime.evaluate', { expression: `(async () => { ${expr} })()`, awaitPromise: true, returnByValue: true })
    if (r.exceptionDetails) throw new Error(r.exceptionDetails.exception?.description ?? r.exceptionDetails.text)
    return r.result.value
  }
  await send('Runtime.enable')
  await send('Page.enable')
  await send('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 0, mobile: false })
  await send('Emulation.setEmulatedMedia', { features: [{ name: 'prefers-color-scheme', value: 'dark' }] })
  if (clear) await send('Emulation.setDefaultBackgroundColorOverride', { color: { r: 0, g: 0, b: 0, a: 0 } })
  if (before) await send('Page.addScriptToEvaluateOnNewDocument', { source: before })
  await send('Page.navigate', { url })
  for (let i = 0; i < 40; i++) {
    await sleep(150)
    const ready = await run('document.body && (document.querySelectorAll("button").length > 0 || document.body.innerText.trim().length > 0)')
    if (ready) break
  }
  await run('await document.fonts.ready')
  await sleep(400)
  const shot = async (name) => {
    await sleep(300)
    const { data } = await send('Page.captureScreenshot', { format: 'png', optimizeForSpeed: true })
    writeFileSync(join(OUT, `${name}.png`), Buffer.from(data, 'base64'))
    console.log('captured', name)
  }
  const clickText = async (selector, text) => {
    const res = await run(`
      const list = [...document.querySelectorAll(${JSON.stringify(selector)})];
      const match = (n) => (n.textContent?.trim() || '') + ' ' + (n.getAttribute('aria-label') || '') + ' ' + (n.getAttribute('title') || '');
      const el = list.find((n) => match(n).includes(${JSON.stringify(text)}));
      if (!el) return list.map(match).map((s) => s.trim()).filter(Boolean).join(' | ');
      el.click();
      return 'OK';
    `)
    if (res !== 'OK') throw new Error(`Could not find ${selector} with "${text}". Available: ${res}`)
    await sleep(450)
  }
  return { run, shot, clickText, close: () => ws.close() }
}

try {
  const onlyAi = process.argv.includes('--only=ai')
  const onlyArabic = process.argv.includes('--only=arabic')
  if (!onlyArabic) {
  // 1. Main English Dark plates
  const app = await openTab(base, { before: "try { localStorage.setItem('strizer.lang', 'en'); } catch {}" })
  await app.clickText('button', 'Dismiss alert')
  await app.clickText('button', 'Blocks view')
  if (!onlyAi) {
    await app.shot('overview-blocks')
    await app.shot('look-strizer')

    // Capture all remaining 4 palettes cleanly on Overview (Blocks view) before triggering AI
    for (const palette of ['nebula', 'aurora', 'neptune', 'pulsar']) {
      await app.run(`document.documentElement.dataset.palette = ${JSON.stringify(palette)};`)
      await app.shot(`look-${palette}`)
    }
    await app.run(`document.documentElement.dataset.palette = 'strizer';`)
    await sleep(250)

    // Pick all safe items for "after cleaning up" projection
    await app.clickText('button', 'Pick what is safe')
    await app.shot('overview-picked')
    await app.clickText('button', 'Clear picks')

    // Trigger inline AI analysis on all drives -> capture active working state
    await app.clickText('button', 'Analyze with AI')
    await sleep(3200)
    await app.shot('ai-live')
  }

  // Run single-drive AI on C: -> wait until finished with findings & "Pick the AI's choices"
  const aiTab = await openTab(base, { before: "try { localStorage.setItem('strizer.lang', 'en'); } catch {}" })
  await aiTab.clickText('button', 'Dismiss alert')
  await aiTab.clickText('button', 'C: Windows')
  await aiTab.clickText('button', 'Blocks view')
  await aiTab.clickText('button', 'Analyze with AI')
  for (let i = 0; i < 80; i++) {
    await sleep(250)
    const done = await aiTab.run(`document.body.innerText.includes("Pick the AI") || document.body.innerText.includes("Analyze again")`)
    if (done) break
  }
  await sleep(350)
  await aiTab.shot('ai-findings')
  aiTab.close()

  if (!onlyAi) {
    // Explore -> Treemap
    await app.clickText('nav button, aside button', 'Explore')
    await app.clickText('button', 'Map')
    await app.shot('explore-map')

    // Trends
    await app.clickText('nav button, aside button', 'Trends')
    await app.shot('trends')

    // History
    await app.clickText('nav button, aside button', 'History')
    await app.shot('history')
  }
  app.close()
  }

  if (!onlyAi) {
    if (!onlyArabic) {
      // 2. Arabic RTL Overview plate
      const ar = await openTab(base, { before: "try { localStorage.setItem('strizer.lang', 'ar'); } catch {}" })
      await sleep(500)
      await ar.run(`
        document.querySelector('.alert button:last-child')?.click();
        const radios = [...document.querySelectorAll('.hero button[role="radio"]')];
        if (radios[1]) radios[1].click();
      `)
      await ar.shot('look-arabic')
      ar.close()
    }

    // 3. Transparent single-line Arabic headline rendered natively by Chromium/DirectWrite
    const html = `<!doctype html><html dir="rtl" lang="ar"><meta charset="utf-8"><style>
      body{margin:0;background:transparent;display:flex;align-items:center;justify-content:center;gap:14px;height:100vh;white-space:nowrap;font:700 34px/1 'Segoe UI','Tahoma',sans-serif;color:#f5f5f5}
      span{color:#f3ba54;direction:ltr;display:inline-block}
    </style><body>دعم كامل للعربية <span>· RTL</span></body></html>`
    const badge = await openTab(`data:text/html;charset=utf-8,${encodeURIComponent(html)}`, { width: 560, height: 76, clear: true })
    await badge.shot('arabic-line')
    badge.close()
  }
} finally {
  edge.kill()
  server.close()
  await sleep(300)
  try { rmSync(PROFILE, { recursive: true, force: true }) } catch {}
}
