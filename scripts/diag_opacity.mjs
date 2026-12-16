import { chromium } from 'playwright'
const browser = await chromium.launch({ headless: true })
const page = await browser.newPage({ viewport: { width: 1440, height: 900 } })
await page.goto('http://127.0.0.1:5173/login', { waitUntil: 'networkidle' })
await page.locator('input').first().fill('admin')
await page.fill('input[type="password"]', 'admin123')
await page.getByRole('button', { name: /进入控制台/ }).click()
await page.waitForURL((u) => !u.pathname.includes('/login'))
await page.waitForTimeout(1500)
await page.evaluate(() => {
  window.__log = []
  const start = performance.now()
  const tick = () => {
    const main = document.querySelector('main .flex-1.px-8') || document.querySelector('main')
    const els = [...main.querySelectorAll('*')]
    const low = els.filter(e => parseFloat(getComputedStyle(e).opacity) < 0.99).map(e => e.tagName + '.' + (e.getAttribute('class')||'').slice(0,40) + ':' + getComputedStyle(e).opacity)
    const anims = document.getAnimations().map(a => (a.animationName||a.constructor.name) + '@' + Math.round(a.currentTime||0) + (a.effect && a.effect.target ? ' ' + a.effect.target.tagName : ''))
    window.__log.push({ t: Math.round(performance.now()-start), low: low.slice(0,6), n: low.length, anims: anims.slice(0,4), rows: document.querySelectorAll('tbody tr').length, h1: document.querySelector('h1')?.textContent })
    if (performance.now()-start < 1200) requestAnimationFrame(tick)
  }
  requestAnimationFrame(tick)
})
await page.getByRole('link', { name: '佣金流水', exact: true }).click()
await page.waitForTimeout(1400)
const log = await page.evaluate(() => window.__log)
for (const l of log) console.log(JSON.stringify(l))
await browser.close()
