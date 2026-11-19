(function () {
  // Получает включённые модули; при ошибке расширения остаются скрытыми.
  var ready = fetch('/api/core/modules', { cache: 'no-store' })
    .then(function (response) {
      if (!response.ok) throw new Error('HTTP ' + response.status)
      return response.json()
    })
    .catch(function (error) {
      console.error('Не удалось загрузить модули:', error)
      return []
    })

  // Возвращает копию дерева data, исключая отключённый Discovery и добавляя точки входа modules.
  function navigation(data, modules) {
    var inventoryEnabled = modules.some(function (mod) { return mod.id === 'inventory' })
    function visible(label) {
      return label !== 'Inventory' && (inventoryEnabled || String(label).toLowerCase() !== 'discovery')
    }
    function copy(value) {
      if (Array.isArray(value)) return value.filter(visible)
      if (!value || typeof value !== 'object') return value
      var result = Object.create(null)
      Object.keys(value).filter(visible).forEach(function (key) { result[key] = copy(value[key]) })
      return result
    }
    var result = copy(data)
    var entries = modules.filter(function (mod) { return mod.frontend })
      .map(function (mod) { return mod.id === 'inventory' ? 'Inventory' : mod.id })
    if (entries.length) result['MP01 Modules'] = entries
    return result
  }

  // Находит frontend выбранного модуля по label и modules; возвращает URL либо пустую строку.
  function entry(label, modules) {
    var module = modules.find(function (mod) {
      return (mod.id === 'inventory' ? 'Inventory' : mod.id) === label && mod.frontend
    })
    return module ? '/' + module.frontend.replace(/^frontend\//, '') : ''
  }

  window.MP01Platform = { ready: ready, navigation: navigation, entry: entry }
})()
