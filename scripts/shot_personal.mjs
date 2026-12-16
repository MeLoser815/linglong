import { chromium } from 'playwright'
import fs from 'fs'

const outDir = '/workspace/commission-site-screenshots/personal'
fs.mkdirSync(outDir, { recursive: true })

const browser = await chromium.launch({ headless: true })
const page = await browser.newPage({ viewport: { width: 1440, height: 900 } })
const errors = []
page.on('pageerror', (e) => errors.push(String(e)))
page.on('console', (msg) => { if (msg.type() === 'error') errors.push('console: ' + msg.text()) })

async function shot(name) {
  const path = outDir + '/' + name + '.png'
  await page.screenshot({ path, fullPage: false })
  console.log('saved', path)
}

await page.goto('http://127.0.0.1:5173/login', { waitUntil: 'networkidle', timeout: 60000 })
await page.waitForTimeout(500)
const inputs = page.locator('input')
await inputs.nth(0).fill('admin')
await inputs.nth(1).fill('admin123')
await page.getByRole('button', { name: /进入控制台|登录/ }).click()
await page.waitForURL((url) => !url.pathname.includes('/login'), { timeout: 20000 })
await page.waitForTimeout(1200)

// Expand personal management via clicking the group button if needed, then screenshot sidebar expanded
const personalBtn = page.getByRole('button', { name: /个人管理/ })
await personalBtn.click()
await page.waitForTimeout(400)
// ensure expanded - if already open from click toggle, click again carefully
const profileLink = page.getByRole('link', { name: '个人中心' })
if (!(await profileLink.isVisible().catch(() => false))) {
  await personalBtn.click()
  await page.waitForTimeout(400)
}
await shot('01-sidebar-personal-expanded')

await page.goto('http://127.0.0.1:5173/profile', { waitUntil: 'networkidle' })
await page.waitForTimeout(1000)
await page.getByText('账号信息').waitFor({ timeout: 10000 })
await shot('02-profile')

await page.goto('http://127.0.0.1:5173/agent-manage', { waitUntil: 'networkidle' })
await page.waitForTimeout(1000)
await page.getByText('新增代理').waitFor({ timeout: 10000 })
await shot('03-agent-manage')

await page.goto('http://127.0.0.1:5173/operation-logs', { waitUntil: 'networkidle' })
await page.waitForTimeout(1000)
await page.getByText('操作日志').first().waitFor({ timeout: 10000 })
await shot('04-operation-logs')

await page.goto('http://127.0.0.1:5173/agent-migrate', { waitUntil: 'networkidle' })
await page.waitForTimeout(1000)
await page.getByText('发起迁移').waitFor({ timeout: 10000 })
await shot('05-agent-migrate')

// sanity existing pages
for (const p of ['/', '/merchants', '/agents']) {
  const resp = await page.goto('http://127.0.0.1:5173' + p, { waitUntil: 'networkidle' })
  console.log('page', p, resp && resp.status())
  await page.waitForTimeout(400)
}

console.log('PAGE_ERRORS_START')
for (const e of errors) console.log(e)
console.log('PAGE_ERRORS_END')
await browser.close()
