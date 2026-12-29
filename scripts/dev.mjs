/**
 * 一条命令起开发环境：Go 后端 8105 + Vite 前端 5173（零依赖，只用 Node 内置模块）。
 * 用法：node scripts/dev.mjs；Ctrl+C 全停。
 */
import { spawn } from 'node:child_process'
import { existsSync } from 'node:fs'
import { networkInterfaces } from 'node:os'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const ROOT = join(dirname(fileURLToPath(import.meta.url)), '..')
const IS_WIN = process.platform === 'win32'

const C = {
  dim: '\x1b[2m',
  red: '\x1b[31m',
  green: '\x1b[32m',
  cyan: '\x1b[36m',
  yellow: '\x1b[33m',
  reset: '\x1b[0m',
}

if (!existsSync(join(ROOT, 'frontend', 'node_modules'))) {
  console.error(`${C.red}[启动失败]${C.reset} 先执行：cd frontend && npm install`)
  process.exit(1)
}

function lanIP() {
  for (const list of Object.values(networkInterfaces())) {
    for (const ni of list ?? []) {
      if (ni.family === 'IPv4' && !ni.internal) return ni.address
    }
  }
  return null
}

const children = []

function run(label, color, cmd, args, cwd) {
  const child = spawn(cmd, args, {
    cwd,
    shell: IS_WIN,
    stdio: ['ignore', 'pipe', 'pipe'],
    env: { ...process.env, FORCE_COLOR: '1' },
  })
  children.push(child)
  const prefix = `${color}${label.padEnd(6)}${C.reset}${C.dim}│${C.reset} `
  const pipe = (stream) => {
    let buf = ''
    stream.setEncoding('utf8')
    stream.on('data', (chunk) => {
      buf += chunk
      const lines = buf.split('\n')
      buf = lines.pop() ?? ''
      for (const line of lines) console.log(prefix + line)
    })
  }
  pipe(child.stdout)
  pipe(child.stderr)
  child.on('exit', (code) => {
    if (code !== 0 && code !== null) console.log(`${prefix}${C.red}已退出，code=${code}${C.reset}`)
  })
  return child
}

function shutdown() {
  for (const child of children) if (!child.killed) child.kill('SIGTERM')
  setTimeout(() => process.exit(0), 200)
}
process.on('SIGINT', shutdown)
process.on('SIGTERM', shutdown)
process.on('exit', () => {
  for (const child of children) if (!child.killed) child.kill('SIGTERM')
})

const ip = lanIP()
console.log(`
${C.cyan}家庭资源中心 · 开发环境${C.reset}

  后端    ${C.dim}http://127.0.0.1:8105${C.reset}
  电脑看  ${C.dim}http://127.0.0.1:5173/pc${C.reset}
${ip ? `  手机看  ${C.green}http://${ip}:5173/m${C.reset}${C.dim}  （需连同一个 Wi-Fi）${C.reset}` : `  ${C.yellow}没检测到局域网 IP，手机可能连不上${C.reset}`}

  ${C.dim}需要本机已安装 Go（1.24+）；Ctrl+C 停止全部${C.reset}
`)

run('后端', C.green, 'go', ['run', './cmd/mediahub', '-port', '8105', '-db', '../data/mediahub.db', '-static', '../frontend/dist'], join(ROOT, 'backend'))
run('前端', C.cyan, 'npm', ['run', 'dev'], join(ROOT, 'frontend'))
