import { chromium } from 'playwright'
import fs from 'fs'
const out = process.argv[2] || '/workspace/commission-site-screenshots/v2/diag'
fs.rmSync(out, { recursive: true, force: true }); fs.mkdirSync(out, { recursive: true })
const browser = await chromium.launch({ headless: true })
const context = await browser.newContext({ viewport: { width: 1440, height: 900 } })
const page = await context.newPage()
const cdp = await context.newCDPSession(page)
const frames = []
const t0 = Date.now()
cdp.on('Page.screencastFrame', async (f) => {
  frames.push({ t: Date.now() - t0, ts: f.metadata.timestamp, data: f.data })
  try { await cdp.send('Page.screencastFrameAck', { sessionId: f.sessionId }) } catch {}
})
await page.goto('http://127.0.0.1:5173/login', { waitUntil: 'networkidle' })
await cdp.send('Page.startScreencast', { format: 'png', everyNthFrame: 1 })
await page.waitForTimeout(500)
await page.locator('input').first().fill('admin')
await page.fill('input[type="password"]', 'admin123')
const marks = {}
marks.login = Date.now() - t0
await page.getByRole('button', { name: /进入控制台/ }).click()
await page.waitForURL((u) => !u.pathname.includes('/login'))
marks.dash = Date.now() - t0
await page.waitForTimeout(1500)
for (const [name, label] of [['comm','佣金流水'],['orders','订单'],['dash2','数据总览'],['rules','分佣规则'],['dash3','数据总览'],['merch','商户管理'],['settle','结算单'],['agents','代理关系']]) {
  marks[name] = Date.now() - t0
  await page.getByRole('link', { name: label, exact: true }).click()
  await page.waitForTimeout(900)
}
await cdp.send('Page.stopScreencast')
frames.forEach((f, i) => fs.writeFileSync(out + '/s' + String(i+1).padStart(4,'0') + '.png', Buffer.from(f.data, 'base64')))
fs.writeFileSync(out + '/meta.json', JSON.stringify({ marks, frames: frames.map((f,i)=>({i:i+1,t:f.t})) }))
console.log(marks, 'frames', frames.length)
await browser.close()
