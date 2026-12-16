import { chromium } from 'playwright'
const b = await chromium.launch(); const p = await b.newPage({viewport:{width:1440,height:900}})
await p.goto('http://127.0.0.1:5173/login',{waitUntil:'networkidle'})
console.log(await p.evaluate(()=>{const h=document.querySelector('h1');return [getComputedStyle(h).fontFamily, document.fonts.check('20px "Noto Serif CJK SC"')]}))
await b.close()