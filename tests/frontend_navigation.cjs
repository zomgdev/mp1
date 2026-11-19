// Проверяет меню оболочки и синтаксис JavaScript без браузера и сторонних библиотек.
const assert = require('node:assert/strict')
const fs = require('node:fs')
const path = require('node:path')
const vm = require('node:vm')
const root = path.resolve(__dirname, '..')

// checkNavigation выполняет platform.js с ответом modules; проверяет видимость меню и неизменность исходного дерева.
// Возвращает Promise<void>; ошибка утверждения означает неуспешную проверку.
async function checkNavigation(modules, enabled) {
  const context = { window: {}, console, fetch: async () => ({ ok: true, json: async () => modules }) }
  vm.runInNewContext(fs.readFileSync(path.join(root, 'frontend/shared/platform.js'), 'utf8'), context)
  const api = context.window.MP01Platform
  const source = { Architecture: ['Discovery', 'Infra layer'], Saved: { Nested: ['Discovery'] }, 'MP01 Modules': ['Inventory'] }
  const before = JSON.stringify(source)
  const tree = api.navigation(source, await api.ready)
  assert.equal(tree.Architecture.includes('Discovery'), enabled)
  assert.equal(tree.Saved.Nested.includes('Discovery'), enabled)
  assert.equal(JSON.stringify(tree).includes('Inventory'), enabled)
  assert.equal(Boolean(api.entry('Inventory', modules)), enabled)
  assert.equal(tree.Architecture.includes('Infra layer'), true)
  assert.equal(JSON.stringify(source), before)
}

// checkSyntax обходит directory и компилирует каждый JavaScript после удаления деклараций import/export.
// Значения не возвращает; ошибка синтаксиса прерывает проверку.
function checkSyntax(directory) {
  for (const entry of fs.readdirSync(directory, { withFileTypes: true })) {
    const filename = path.join(directory, entry.name)
    if (entry.isDirectory()) checkSyntax(filename)
    else if (entry.name.endsWith('.js')) {
      const source = fs.readFileSync(filename, 'utf8').replace(/^import .*$/gm, '').replace(/^export /gm, '')
      new vm.Script(source, { filename })
    }
  }
}

checkNavigation([{ id: 'core' }, { id: 'inventory', frontend: 'frontend/modules/extensions/inventory/index.html' }], true)
  .then(() => checkNavigation([{ id: 'core' }], false))
  .then(() => {
    checkSyntax(path.join(root, 'frontend'))
    console.log('Меню inventory: включение/отключение, сохранение старых пунктов и синтаксис JavaScript — успешно')
  })
