import { chromium } from 'playwright'
import fs from 'fs'

const outDir = '/workspace/commission-site-screenshots'
fs.mkdirSync(outDir, { recursive: true })

const browser = await chromium.launch({ headless: true })
const page = await browser.newPage({ viewport: { width: 1440, height: 900 } })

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
await page.waitForTimeout(800)
await shot('01-login')

// login
await page.fill('input[type="password"], input[autocomplete="current-password"]', 'admin123')
// username already filled with admin
const userInput = page.locator('input').first()
await userInput.fill('admin')
await page.getByRole('button', { name: /进入控制台|登录/ }).click()
await page.waitForURL('**/', { timeout: 15000 }).catch(() => {})
await page.waitForTimeout(1500)
await shot('02-dashboard')

await page.goto('http://127.0.0.1:5173/commissions', { waitUntil: 'networkidle' })
await page.waitForTimeout(1000)
await shot('03-commissions')

await page.goto('http://127.0.0.1:5173/orders', { waitUntil: 'networkidle' })
await page.waitForTimeout(1000)
await shot('04-orders')

console.log('PAGE_ERRORS_START')
for (const e of errors) console.log(e)
console.log('PAGE_ERRORS_END')

await browser.close()
