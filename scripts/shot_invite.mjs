import { chromium } from 'playwright'
import fs from 'fs'

const outDir = '/workspace/commission-site-screenshots/invite'
fs.mkdirSync(outDir, { recursive: true })
const API = 'http://127.0.0.1:8080'

async function apiLogin(user, pass) {
  const res = await fetch(API + '/api/auth/login', {
    method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username: user, password: pass }),
  })
  const data = await res.json()
  if (data.code !== 0) throw new Error('login ' + user + ' ' + JSON.stringify(data))
  return data.data.token
}

async function putInvite(token, enabled, code) {
  const body = { enabled }
  if (enabled) body.invite_code = code
  const res = await fetch(API + '/api/profile/invite-code', {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + token },
    body: JSON.stringify(body),
  })
  const data = await res.json()
  if (data.code !== 0) throw new Error('invite ' + JSON.stringify(data))
  return data.data
}

// setup: ensure admin off; agent01 on with LINYUAN1; agent03 on with HANLEI1 for reject demo
const adminTok = await apiLogin('admin', 'admin123')
await putInvite(adminTok, false)
const a1 = await apiLogin('agent01', 'agent123')
await putInvite(a1, true, 'LINYUAN1')
const a3 = await apiLogin('agent03', 'agent123')
await putInvite(a3, true, 'HANLEI1')
console.log('api setup ok')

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

async function login(user, pass) {
  await page.goto('http://127.0.0.1:5173/login', { waitUntil: 'networkidle', timeout: 60000 })
  await page.evaluate(() => localStorage.clear())
  await page.reload({ waitUntil: 'networkidle' })
  await page.waitForTimeout(300)
  const inputs = page.locator('input')
  await inputs.nth(0).fill(user)
  await inputs.nth(1).fill(pass)
  await page.getByRole('button', { name: /进入控制台|登录/ }).click()
  await page.waitForURL((url) => !url.pathname.includes('/login'), { timeout: 20000 })
  await page.waitForTimeout(700)
}

async function selectAgentByText(text) {
  const agentSelect = page.locator('select').first()
  const val = await agentSelect.locator('option').evaluateAll((opts, t) => {
    const hit = opts.find((o) => (o.textContent || '').includes(t))
    return hit ? hit.value : ''
  }, text)
  if (!val) throw new Error('option not found: ' + text)
  await agentSelect.selectOption(val)
}

// 1 admin profile disabled
await login('admin', 'admin123')
await page.goto('http://127.0.0.1:5173/profile', { waitUntil: 'networkidle' })
await page.getByText('我的邀请码').waitFor({ timeout: 10000 })
await page.getByText('未开启').first().waitFor({ timeout: 5000 })
await page.waitForTimeout(500)
await shot('01-profile-invite-disabled')

// 2 agent01 enabled + change entry
await login('agent01', 'agent123')
await page.goto('http://127.0.0.1:5173/profile', { waitUntil: 'networkidle' })
await page.getByText('我的邀请码').waitFor({ timeout: 10000 })
await page.getByText('已开启').first().waitFor({ timeout: 5000 })
await page.getByRole('button', { name: '更改邀请码' }).waitFor({ timeout: 5000 })
await page.getByText('LINYUAN1').first().waitFor({ timeout: 5000 })
await page.waitForTimeout(500)
await shot('02-profile-invite-enabled')

// 3 migrate success preview
await login('admin', 'admin123')
await page.goto('http://127.0.0.1:5173/agent-migrate', { waitUntil: 'networkidle' })
await page.getByText('发起迁移').waitFor({ timeout: 10000 })
await selectAgentByText('北京区域·陆宁')
await page.getByPlaceholder('上级代理的登录用户名').fill('agent01')
await page.getByPlaceholder('上级已开启的邀请码').fill('LINYUAN1')
await page.getByRole('button', { name: '预览影响' }).click()
await page.getByText('迁移预览').waitFor({ timeout: 10000 })
await page.getByText('满足（上级 ≥ 自己）').waitFor({ timeout: 5000 })
await page.waitForTimeout(500)
await shot('03-migrate-preview-success')

// 4 rate reject
await selectAgentByText('华东总代')
await page.getByPlaceholder('上级代理的登录用户名').fill('agent03')
await page.getByPlaceholder('上级已开启的邀请码').fill('HANLEI1')
await page.getByRole('button', { name: '预览影响' }).click()
await page.waitForTimeout(900)
await page.getByText(/费率必须|费率/).first().waitFor({ timeout: 10000 })
await shot('04-migrate-rate-rejected')

// 5 agent manage
await page.goto('http://127.0.0.1:5173/agent-manage', { waitUntil: 'networkidle' })
await page.getByText('新增代理').waitFor({ timeout: 10000 })
await page.getByText('agent01').first().waitFor({ timeout: 10000 })
await page.waitForTimeout(600)
await shot('05-agent-manage-account-rate')

// cleanup: disable agent03 invite; keep agent01 LINYUAN1 for enabled screenshot state
await putInvite(a3, false)
console.log('cleanup: disabled agent03 invite; agent01 remains LINYUAN1')

console.log('PAGE_ERRORS_START')
for (const e of errors) console.log(e)
console.log('PAGE_ERRORS_END')
await browser.close()
