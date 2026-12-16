import { chromium } from 'playwright'
import fs from 'fs'

const outDir = '/workspace/commission-site-screenshots/personal'
fs.mkdirSync(outDir, { recursive: true })

const browser = await chromium.launch({ headless: true })
const page = await browser.newPage({ viewport: { width: 1440, height: 900 } })
const errors = []
page.on('pageerror', (e) => errors.push(String(e)))
page.on('console', (msg) => { if (msg.type() === 'error') errors.push('console: ' + msg.text()) })

async function login() {
  await page.goto('http://127.0.0.1:5173/login', { waitUntil: 'networkidle', timeout: 60000 })
  const inputs = page.locator('input')
  await inputs.nth(0).fill('admin')
  await inputs.nth(1).fill('admin123')
  await page.getByRole('button', { name: /进入控制台|登录/ }).click()
  await page.waitForURL((url) => !url.pathname.includes('/login'), { timeout: 20000 })
  await page.waitForTimeout(800)
}

async function measure() {
  return page.evaluate(() => {
    const nav = document.querySelector('nav')
    const active = nav.querySelector('[data-active="true"]')
    const ind = nav.querySelector('.nav-indicator')
    const ar = active.getBoundingClientRect()
    const ir = ind.getBoundingClientRect()
    return {
      path: location.pathname,
      label: active.textContent.trim(),
      activeTop: Math.round(ar.top * 10) / 10,
      indicatorTop: Math.round(ir.top * 10) / 10,
      activeH: Math.round(ar.height * 10) / 10,
      indicatorH: Math.round(ir.height * 10) / 10,
      delta: Math.round((ir.top - ar.top) * 10) / 10,
      opacity: getComputedStyle(ind).opacity,
    }
  })
}

async function widths(sel) {
  return page.evaluate((s) => {
    const nodes = [...document.querySelectorAll(s)]
    return nodes.map((n) => ({
      tag: n.tagName,
      ph: n.getAttribute('placeholder') || n.getAttribute('aria-label') || n.textContent.trim().slice(0, 12),
      w: Math.round(n.getBoundingClientRect().width),
      top: Math.round(n.getBoundingClientRect().top),
    }))
  }, sel)
}

await login()

const checks = []
const pages = [
  ['/', '数据总览'],
  ['/merchants', '商户管理'],
  ['/agents', '代理关系'],
  ['/orders', '订单'],
  ['/commissions', '佣金流水'],
  ['/settlements', '结算单'],
  ['/rules', '分佣规则'],
  ['/profile', '个人中心'],
  ['/agent-manage', '代理管理'],
  ['/operation-logs', '操作日志'],
  ['/agent-migrate', '上级迁移'],
]

for (const [path] of pages) {
  await page.goto('http://127.0.0.1:5173' + path, { waitUntil: 'networkidle' })
  await page.waitForTimeout(900)
  const m = await measure()
  checks.push(m)
  console.log('ALIGN', JSON.stringify(m))
}

// collapse then expand while on profile, remeasure
await page.goto('http://127.0.0.1:5173/profile', { waitUntil: 'networkidle' })
await page.waitForTimeout(800)
await page.getByRole('button', { name: /个人管理/ }).click()
await page.waitForTimeout(700)
await page.getByRole('button', { name: /个人管理/ }).click()
await page.waitForTimeout(800)
const afterToggle = await measure()
console.log('AFTER_TOGGLE', JSON.stringify(afterToggle))

// screenshots
await page.goto('http://127.0.0.1:5173/profile', { waitUntil: 'networkidle' })
await page.waitForTimeout(1000)
await page.getByText('账号信息').waitFor()
const m01 = await measure()
console.log('SHOT01', JSON.stringify(m01))
await page.screenshot({ path: outDir + '/01-sidebar-personal-expanded.png' })
await page.screenshot({ path: outDir + '/02-profile.png' })

await page.goto('http://127.0.0.1:5173/agent-manage', { waitUntil: 'networkidle' })
await page.waitForTimeout(1000)
await page.getByText('新增代理').waitFor()
console.log('SHOT03', JSON.stringify(await measure()))
console.log('AGENT_FILTERS', JSON.stringify(await widths('main input, main select, main button')))
await page.screenshot({ path: outDir + '/03-agent-manage.png' })

await page.goto('http://127.0.0.1:5173/operation-logs', { waitUntil: 'networkidle' })
await page.waitForTimeout(1000)
await page.getByText('只读审计').waitFor()
console.log('SHOT04', JSON.stringify(await measure()))
console.log('LOG_FILTERS', JSON.stringify(await widths('main input, main select, main button, main label')))
const actions = await page.evaluate(() => {
  const ths = [...document.querySelectorAll('th')].map((t) => t.textContent.trim())
  const idx = ths.indexOf('动作')
  const vals = [...document.querySelectorAll('tbody tr')].map((tr) => tr.children[idx]?.textContent.trim())
  return { idx, vals }
})
console.log('ACTIONS', JSON.stringify(actions))
await page.screenshot({ path: outDir + '/04-operation-logs.png' })

await page.goto('http://127.0.0.1:5173/agent-migrate', { waitUntil: 'networkidle' })
await page.waitForTimeout(1000)
await page.getByText('发起迁移').waitFor()
console.log('SHOT05', JSON.stringify(await measure()))
await page.screenshot({ path: outDir + '/05-agent-migrate.png' })

// merchants input width should stay wide
await page.goto('http://127.0.0.1:5173/merchants', { waitUntil: 'networkidle' })
await page.waitForTimeout(600)
console.log('MERCHANT_INPUT', JSON.stringify(await widths('main input')))

const profileText = await page.goto('http://127.0.0.1:5173/profile', { waitUntil: 'networkidle' }).then(() => page.locator('main').innerText())
console.log('PROFILE_HAS_DISPLAY', profileText.includes('显示名'))

console.log('PAGE_ERRORS_START')
for (const e of errors) console.log(e)
console.log('PAGE_ERRORS_END')
await browser.close()
