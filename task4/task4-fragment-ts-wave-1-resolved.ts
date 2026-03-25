// Исправленный вариант task4-fragment-ts-wave-1.ts: загрузка списка устройств,
// фильтрация по hostname, устойчивость к ошибкам HTTP/JSON и к «гонкам» при вводе.

type Device = {
  id: number
  hostname: string
  ip: string
}

const API_DEVICES_URL = '/api/devices'
const SEARCH_DEBOUNCE_MS = 300

async function fetchDevices(signal?: AbortSignal): Promise<Device[]> {
  const res = await fetch(API_DEVICES_URL, { signal })
  if (!res.ok) {
    throw new Error(`devices request failed: ${res.status} ${res.statusText}`)
  }
  const raw: unknown = await res.json()
  if (!Array.isArray(raw)) {
    throw new Error('devices response: expected JSON array')
  }
  return raw as Device[]
}

/** Чистая функция: без глобального состояния, удобна для тестов. */
export function filterDevicesByHostname(devices: Device[], search: string): Device[] {
  const q = search.trim().toLowerCase()
  if (q === '') return devices
  return devices.filter((d) => d.hostname.toLowerCase().includes(q))
}

export type LoadDevicesResult = {
  devices: Device[]
  filtered: Device[]
}

/**
 * Загрузка и фильтрация без побочных эффектов на модуль.
 * Передайте AbortSignal, чтобы отменять устаревшие запросы (например, при новом вводе в поиске).
 */
export async function loadAndFilterDevices(
  search: string,
  options?: { signal?: AbortSignal },
): Promise<LoadDevicesResult> {
  const data = await fetchDevices(options?.signal)
  const filtered = filterDevicesByHostname(data, search)
  return { devices: data, filtered }
}

/** Обёртка с корректным сбросом флага загрузки при любой ошибке. */
export async function loadAndFilterDevicesWithLoading(
  search: string,
  setLoading: (v: boolean) => void,
  options?: { signal?: AbortSignal },
): Promise<LoadDevicesResult> {
  setLoading(true)
  try {
    return await loadAndFilterDevices(search, options)
  } finally {
    setLoading(false)
  }
}

function debounce<T extends (...args: unknown[]) => void>(fn: T, ms: number): (...args: Parameters<T>) => void {
  let t: ReturnType<typeof setTimeout> | undefined
  return (...args: Parameters<T>) => {
    clearTimeout(t)
    t = setTimeout(() => fn(...args), ms)
  }
}

/** Пример: debounce + отмена предыдущего fetch через AbortController */
export function attachSearchExample(root: ParentNode = document): () => void {
  const searchInput = root.querySelector<HTMLInputElement>('#search')
  if (!searchInput) return () => {}

  let abortPrev: AbortController | undefined

  const run = debounce(() => {
    abortPrev?.abort()
    const ac = new AbortController()
    abortPrev = ac

    void (async () => {
      try {
        const { filtered } = await loadAndFilterDevices(searchInput.value, {
          signal: ac.signal,
        })
        console.log('Devices:', filtered)
      } catch (e) {
        if (e instanceof Error && e.name === 'AbortError') return
        console.error(e)
      }
    })()
  }, SEARCH_DEBOUNCE_MS)

  searchInput.addEventListener('input', run)
  return () => {
    abortPrev?.abort()
    searchInput.removeEventListener('input', run)
  }
}

// Только в браузере (не вызывать при SSR без document)
if (typeof document !== 'undefined') {
  attachSearchExample()
}
