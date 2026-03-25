import { useEffect, useMemo, useState } from 'react';
import type { Device, DevicePayload } from './types';
import { createDevice, deleteDevice, listDevices, setDeviceStatus, updateDevice } from './api/devices';

type ActiveFilter = 'all' | 'active' | 'inactive';

function useDebounced(value: string, delayMs: number) {
  const [v, setV] = useState(value);
  useEffect(() => {
    const t = setTimeout(() => setV(value), delayMs);
    return () => clearTimeout(t);
  }, [value, delayMs]);
  return v;
}

const emptyForm: DevicePayload = {
  hostname: '',
  ip: '',
  location: '',
  is_active: true,
};

export function App() {
  const [items, setItems] = useState<Device[]>([]);
  const [loading, setLoading] = useState(false);
  const [listErr, setListErr] = useState<string | null>(null);

  const [search, setSearch] = useState('');
  const debouncedSearch = useDebounced(search, 250);
  const [activeFilter, setActiveFilter] = useState<ActiveFilter>('all');

  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<Device | null>(null);
  const [form, setForm] = useState<DevicePayload>(emptyForm);
  const [formErr, setFormErr] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  const [statusConfirm, setStatusConfirm] = useState<Device | null>(null);
  const [statusToggling, setStatusToggling] = useState(false);

  const query = useMemo(() => {
    const q: { is_active?: boolean; search?: string } = {};
    if (activeFilter === 'active') q.is_active = true;
    if (activeFilter === 'inactive') q.is_active = false;
    if (debouncedSearch.trim()) q.search = debouncedSearch.trim();
    return q;
  }, [activeFilter, debouncedSearch]);

  async function refresh() {
    setLoading(true);
    setListErr(null);
    try {
      const data = await listDevices(query);
      setItems(data);
    } catch (e) {
      setListErr(e instanceof Error ? e.message : 'Ошибка');
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    refresh();
  }, [query.is_active, query.search]);

  function openCreate() {
    setEditing(null);
    setForm({ ...emptyForm });
    setFormErr(null);
    setModalOpen(true);
  }

  function openEdit(d: Device) {
    setEditing(d);
    setForm({
      hostname: d.hostname,
      ip: d.ip,
      location: d.location,
      is_active: d.is_active,
    });
    setFormErr(null);
    setModalOpen(true);
  }

  function closeModal() {
    setModalOpen(false);
    setFormErr(null);
    setSaving(false);
  }

  useEffect(() => {
    if (!modalOpen) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') closeModal();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [modalOpen]);

  useEffect(() => {
    if (!statusConfirm) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && !statusToggling) setStatusConfirm(null);
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [statusConfirm, statusToggling]);

  async function submit() {
    setFormErr(null);
    setSaving(true);
    try {
      if (editing) {
        await updateDevice(editing.id, form);
      } else {
        await createDevice(form);
      }
      await refresh();
      closeModal();
    } catch (e) {
      setFormErr(e instanceof Error ? e.message : 'Ошибка');
    } finally {
      setSaving(false);
    }
  }

  async function confirmStatusToggle() {
    if (!statusConfirm) return;
    const d = statusConfirm;
    setStatusToggling(true);
    setListErr(null);
    try {
      await setDeviceStatus(d.id, !d.is_active);
      setStatusConfirm(null);
      await refresh();
    } catch (e) {
      setListErr(e instanceof Error ? e.message : 'Ошибка');
    } finally {
      setStatusToggling(false);
    }
  }

  async function onDelete(d: Device) {
    const ok = confirm(`Удалить устройство ${d.hostname}? (мягкое удаление)`);
    if (!ok) return;
    setListErr(null);
    try {
      await deleteDevice(d.id);
      await refresh();
    } catch (e) {
      setListErr(e instanceof Error ? e.message : 'Ошибка');
    }
  }

  return (
    <div className="container">
      <h1 style={{ margin: '0 0 12px 0' }}>Устройства</h1>

      <div className="card" style={{ marginBottom: 12 }}>
        <div className="row">
          <input
            placeholder="Поиск по hostname..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            style={{ minWidth: 240 }}
          />
          <select value={activeFilter} onChange={(e) => setActiveFilter(e.target.value as ActiveFilter)}>
            <option value="all">Все</option>
            <option value="active">Только активные</option>
            <option value="inactive">Только неактивные</option>
          </select>
          <button type="button" className="secondary" onClick={refresh}>
            Обновить
          </button>
          <button type="button" onClick={openCreate}>
            Новое устройство
          </button>
          {loading && <span className="muted">Загрузка...</span>}
        </div>
        {listErr && <div style={{ marginTop: 10, color: '#b91c1c' }}>{listErr}</div>}
      </div>

      <div className="card">
        <table>
          <thead>
            <tr>
              <th>Hostname</th>
              <th>IP</th>
              <th>Location</th>
              <th>Status</th>
              <th>Created</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            {items.length === 0 && !loading ? (
              <tr>
                <td colSpan={6} className="muted">
                  Пусто
                </td>
              </tr>
            ) : (
              items.map((d) => (
                <tr key={d.id}>
                  <td>{d.hostname}</td>
                  <td>{d.ip}</td>
                  <td>{d.location || <span className="muted">—</span>}</td>
                  <td>
                    <button
                      type="button"
                      className={`badge ${d.is_active ? 'active' : 'inactive'} badge--clickable`}
                      onClick={() => setStatusConfirm(d)}
                      title="Сменить статус"
                    >
                      {d.is_active ? 'active' : 'inactive'}
                    </button>
                  </td>
                  <td className="muted">{new Date(d.created_at).toLocaleString()}</td>
                  <td style={{ whiteSpace: 'nowrap' }}>
                    <button type="button" className="secondary" onClick={() => openEdit(d)} style={{ marginRight: 8 }}>
                      Изменить
                    </button>
                    <button type="button" className="danger" onClick={() => onDelete(d)}>
                      Удалить
                    </button>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      {statusConfirm && (
        <div
          className="modal-backdrop modal-backdrop--confirm"
          role="presentation"
          onMouseDown={(e) => {
            if (e.target === e.currentTarget && !statusToggling) setStatusConfirm(null);
          }}
        >
          <div
            className="modal modal--confirm"
            role="dialog"
            aria-modal="true"
            aria-labelledby="status-confirm-title"
            onMouseDown={(e) => e.stopPropagation()}
          >
            <div className="modal-header">
              <h2 id="status-confirm-title">Смена статуса</h2>
              <button
                type="button"
                className="secondary modal-close"
                onClick={() => !statusToggling && setStatusConfirm(null)}
                aria-label="Закрыть"
                disabled={statusToggling}
              >
                ×
              </button>
            </div>
            <div className="modal-body">
              <p className="modal-confirm-text">Сменить статус?</p>
              <div className="modal-actions">
                <button type="button" className="secondary" onClick={() => setStatusConfirm(null)} disabled={statusToggling}>
                  Нет
                </button>
                <button type="button" onClick={confirmStatusToggle} disabled={statusToggling}>
                  {statusToggling ? '…' : 'Да'}
                </button>
              </div>
            </div>
          </div>
        </div>
      )}

      {modalOpen && (
        <div
          className="modal-backdrop"
          role="presentation"
          onMouseDown={(e) => {
            if (e.target === e.currentTarget) closeModal();
          }}
        >
          <div
            className="modal"
            role="dialog"
            aria-modal="true"
            aria-labelledby="device-dialog-title"
            onMouseDown={(e) => e.stopPropagation()}
          >
            <div className="modal-header">
              <h2 id="device-dialog-title">{editing ? 'Редактирование устройства' : 'Новое устройство'}</h2>
              <button type="button" className="secondary modal-close" onClick={closeModal} aria-label="Закрыть">
                ×
              </button>
            </div>
            <div className="modal-body">
              {formErr && <p className="modal-error">{formErr}</p>}
              <div className="field">
                <span className="muted">Hostname</span>
                <input
                  autoFocus
                  value={form.hostname}
                  onChange={(e) => setForm({ ...form, hostname: e.target.value })}
                />
              </div>
              <div className="field">
                <span className="muted">IP</span>
                <input value={form.ip} onChange={(e) => setForm({ ...form, ip: e.target.value })} />
              </div>
              <div className="field">
                <span className="muted">Location</span>
                <input value={form.location} onChange={(e) => setForm({ ...form, location: e.target.value })} />
              </div>
              <div className="field">
                <span className="muted">Активно</span>
                <select
                  value={String(form.is_active ?? true)}
                  onChange={(e) => setForm({ ...form, is_active: e.target.value === 'true' })}
                >
                  <option value="true">Да</option>
                  <option value="false">Нет</option>
                </select>
              </div>
              <div className="modal-actions">
                <button type="button" className="secondary" onClick={closeModal} disabled={saving}>
                  Отмена
                </button>
                <button type="button" onClick={submit} disabled={saving}>
                  {saving ? 'Сохранение…' : editing ? 'Сохранить' : 'Создать'}
                </button>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
