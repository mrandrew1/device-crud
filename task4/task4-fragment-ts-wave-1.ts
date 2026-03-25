// ВНИМАНИЕ: в этом фрагменте есть несколько ошибок и плохих практик.
// Кандидату нужно:
// 1) Найти и описать проблемы.
// 2) Предложить, как переписать код лучше.

type Device = {
  id: number
  hostname: string
  ip: string
}

// Имитация запроса к API
async function fetchDevices(): Promise<Device[]> {
  // res.ok не проверяется: при 4xx/5xx тело всё равно парсится как JSON — часто падает или возвращается «мусор».
  // Нет таймаута/AbortSignal: «висящий» fetch может ждать неограниченно долго.
  const res = await fetch('/api/devices')
  // res.json() может кинуть SyntaxError; приведение as Device[] скрывает неверную форму ответа (не массив, другие поля).
  return (await res.json()) as Device[]
}

// Глобальные let-мутables: гонки при параллельных вызовах (два load подряд), сложно тестировать, неочевидный порядок обновления UI.
let devices: Device[] = []
let isLoading = false

export async function loadAndFilterDevices(search: string) {
  isLoading = true

  // Нет try/finally: при исключении в fetchDevices/JSON isLoading останется true — «вечная загрузка».
  const data = await fetchDevices()

  // Побочный эффект + общий кэш: два параллельных запроса — последний перезапишет devices, порядок завершения не гарантирован.
  devices = data

  // indexOf без toLowerCase/trim: поиск чувствителен к регистру и пробелам; для пустой строки filter пропускает все — ок, но trim обычно ожидают у search.
  const filtered = devices.filter((d) => d.hostname.indexOf(search) >= 0)

  // Сброс isLoading только на «счастливом» пути; при ошибке выше строка не выполнится (и без try/finally хуже).
  isLoading = false

  // Функция и мутирует модуль (devices, isLoading), и возвращает значение — смешение ответственности, нечистая функция.
  return filtered
}

// Пример использования (упрощённо)
async function example() {
  const searchInput: HTMLInputElement | null = document.querySelector('#search')
  if (searchInput) {
    // Каждый keypress — новый await loadAndFilterDevices: N запросов подряд, нет отмены предыдущего (race), нет debounce.
    searchInput.oninput = async () => {
      const list = await loadAndFilterDevices(searchInput.value)
      console.log('Devices:', list)
    }
  }
}

example()
