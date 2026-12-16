import { chromium } from 'playwright'
import fs from 'fs'
import { spawnSync } from 'child_process'

const outDir = '/workspace/commission-site-screenshots/v5'
fs.mkdirSync(outDir, { recursive: true })
fs.mkdirSync(`${outDir}/frames`, { recursive: true })

const browser = await chromium.launch({ headless: true })
const context = await browser.newContext({
  viewport: { width: 1440, height: 900 },
  recordVideo: { dir: outDir, size: { width: 1440, height: 900 } },
})
const page = await context.newPage()
const errors = []
page.on('pageerror', (e) => errors.push(String(e)))
page.on('console', (msg) => {
  if (msg.type() === 'error') errors.push(msg.text())
})

async function shot(name) {
  const path = `${outDir}/${name}.png`
  await page.screenshot({ path, fullPage: false })
  console.log('saved', path)
}

await page.goto('http://127.0.0.1:5173/login', { waitUntil: 'networkidle', timeout: 60000 })
await page.evaluate(() => localStorage.clear())
await page.reload({ waitUntil: 'networkidle' })
await page.waitForTimeout(1600) // wait for pagoda SVG draw
await shot('01-login')

await page.locator('input').first().fill('admin')
await page.fill('input[type="password"]', 'admin123')
await page.getByRole('button', { name: /进入控制台/ }).click()
await page.waitForURL((url) => !url.pathname.includes('/login'), { timeout: 15000 })
await page.waitForTimeout(2000)
await shot('02-dashboard')

const card = page.locator('main .pagoda-card').first()
await card.hover()
await page.waitForTimeout(550)
await shot('05-dashboard-card-hover')

await page.getByRole('link', { name: '佣金流水' }).hover()
await page.waitForTimeout(400)
await shot('06-nav-hover')
await page.getByRole('link', { name: '佣金流水' }).click()
await page.waitForTimeout(1300)
await shot('03-commissions')

const row = page.locator('tbody tr').nth(1)
if (await row.count()) {
  await row.hover()
  await page.waitForTimeout(500)
  await shot('07-table-row-hover')
}

await page.getByRole('link', { name: '订单' }).click()
await page.waitForTimeout(1300)
await shot('04-orders')

const ordersRow = page.locator('tbody tr').nth(2)
if (await ordersRow.count()) {
  await ordersRow.hover()
  await page.waitForTimeout(400)
}

// navigate for transition recording
await page.getByRole('link', { name: '数据总览' }).click()
await page.waitForTimeout(1500)
await page.getByRole('link', { name: '佣金流水' }).click()
await page.waitForTimeout(1100)
await page.getByRole('link', { name: '订单' }).click()
await page.waitForTimeout(1100)
await page.getByRole('link', { name: '数据总览' }).click()
await page.waitForTimeout(1000)

console.log('PAGE_ERRORS_START')
for (const e of errors) console.log(e)
console.log('PAGE_ERRORS_END')

const videoPath = await page.video()?.path()
await context.close()
await browser.close()

if (videoPath && fs.existsSync(videoPath)) {
  const mp4 = `${outDir}/interaction-demo.mp4`
  const conv = spawnSync('ffmpeg', ['-y', '-i', videoPath, '-c:v', 'libx264', '-pix_fmt', 'yuv420p', '-movflags', '+faststart', mp4], {
    encoding: 'utf8',
  })
  console.log('ffmpeg_status', conv.status)
  if (conv.status === 0) {
    console.log('saved', mp4)
    try { fs.unlinkSync(videoPath) } catch {}

    // extract frames for transition check
    const frames = spawnSync('ffmpeg', ['-y', '-i', mp4, '-vf', 'fps=8', `${outDir}/frames/f-%04d.png`], { encoding: 'utf8' })
    console.log('frames_status', frames.status)
    const count = fs.readdirSync(`${outDir}/frames`).filter((f) => f.endsWith('.png')).length
    console.log('frame_count', count)
  } else {
    console.log(conv.stderr?.slice(-800))
  }
} else {
  console.log('NO_VIDEO')
}
