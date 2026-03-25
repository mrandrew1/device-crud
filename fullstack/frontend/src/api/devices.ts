import type { Device, DevicePayload, DevicesQuery } from '../types';

const baseUrl = import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8080';

type ApiError = { error: string };

async function readJson<T>(res: Response): Promise<T> {
  const text = await res.text();
  if (!text) return undefined as T;
  return JSON.parse(text) as T;
}

async function ensureOk(res: Response): Promise<void> {
  if (res.ok) return;
  let msg = `HTTP ${res.status}`;
  try {
    const body = await readJson<ApiError>(res);
    if (body?.error) msg = body.error;
  } catch {
    // ignore
  }
  throw new Error(msg);
}

export async function listDevices(q: DevicesQuery): Promise<Device[]> {
  const url = new URL('/devices', baseUrl);
  if (typeof q.is_active === 'boolean') url.searchParams.set('is_active', String(q.is_active));
  if (q.search) url.searchParams.set('search', q.search);

  const res = await fetch(url, { method: 'GET' });
  await ensureOk(res);
  return readJson<Device[]>(res);
}

export async function createDevice(payload: DevicePayload): Promise<Device> {
  const res = await fetch(new URL('/devices', baseUrl), {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  });
  await ensureOk(res);
  return readJson<Device>(res);
}

export async function updateDevice(id: string, payload: DevicePayload): Promise<Device> {
  const res = await fetch(new URL(`/devices/${id}`, baseUrl), {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  });
  await ensureOk(res);
  return readJson<Device>(res);
}

export async function deleteDevice(id: string): Promise<void> {
  const res = await fetch(new URL(`/devices/${id}`, baseUrl), { method: 'DELETE' });
  await ensureOk(res);
}

export async function setDeviceStatus(id: string, is_active: boolean): Promise<Device> {
  const res = await fetch(new URL(`/devices/${id}/status`, baseUrl), {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ is_active }),
  });
  await ensureOk(res);
  return readJson<Device>(res);
}

