import { chromium } from 'playwright'
import fs from 'fs'
const outDir = '/workspace/commission-site-screenshots/personal'
const browser = await chromium.launch({ headless: true })
const page = await browser.newPage({ viewport: { width: 1440, height: 900 } })
await page.goto('http://127.0.0.1:5173/login', { waitUntil: 'networkidle' })
const inputs = page.locator('input')
await inputs.nth(0).fill('admin')
await inputs.nth(1).fill('admin123')
await page.getByRole('button', { name: /进入控制台|登录/ }).click()
await page.waitForURL((url) => !url.pathname.includes('/login'), { timeout: 20000 })
await page.goto('http://127.0.0.1:5173/agent-migrate', { waitUntil: 'networkidle' })
await page.waitForTimeout(1200)
await page.getByText('迁移记录').waitFor()
await page.screenshot({ path: outDir + '/05-agent-migrate.png', fullPage: false })
console.log('updated 05')
// also refresh 01 with personal expanded while on migrate page
await page.screenshot({ path: outDir + '/01-sidebar-personal-expanded.png', fullPage: false })
console.log('updated 01')
await browser.close()
