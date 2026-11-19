// checkStatus запрашивает демонстрационный статус и показывает результат в области status; возвращает Promise<void>.
async function checkStatus() {
  const output = document.getElementById('status')
  const button = document.getElementById('check-status')
  button.disabled = true
  try {
    const response = await fetch('/api/inventory/status', { cache: 'no-store' })
    if (!response.ok) throw new Error(`HTTP ${response.status}`)
    output.textContent = JSON.stringify(await response.json(), null, 2)
  } catch (error) {
    output.textContent = `Ошибка: ${error.message}`
  } finally {
    button.disabled = false
  }
}

document.getElementById('check-status').addEventListener('click', checkStatus)
checkStatus()
