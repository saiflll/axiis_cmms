import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import type FullCalendar from '@fullcalendar/react';
import api from 'src/utils/api';
import { toYMD } from 'src/utils/dateFormat';
import { pillarColor } from 'src/utils/pillars';
import {
  CATEGORY_BORDER,
  CATEGORY_COLOR,
  PREVENTIVE_COLOR,
  todoDate,
  toCategory
} from '../constants';
import type { AgendaItem, Cursor, PmForm, TodoForm, TodoItem } from '../types';

const emptyTodoForm = (date: string): TodoForm => ({
  uraian: '',
  pic: '',
  note: '',
  startDate: date,
  endDate: date,
  category: 'INTERNAL'
});

const emptyPmForm = (date: string): PmForm => ({
  name: '',
  description: '',
  dueDate: date,
  frequencyDays: '30',
  assetId: ''
});

/** State + aksi halaman Date. Komponen hanya menerima hasilnya. */
export default function useTodos() {
  const calendarRef = useRef<FullCalendar | null>(null);
  const today = toYMD(new Date());

  const [items, setItems] = useState<TodoItem[]>([]);
  const [agenda, setAgenda] = useState<AgendaItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [cursor, setCursor] = useState<Cursor>(() => {
    const d = new Date();
    return { y: d.getFullYear(), m: d.getMonth() };
  });
  const [selected, setSelected] = useState(today);

  const [form, setForm] = useState<TodoForm>(() => emptyTodoForm(today));
  const [editingId, setEditingId] = useState<number | null>(null);
  const [saving, setSaving] = useState(false);
  const [openAgendaDialog, setOpenAgendaDialog] = useState(false);

  const [pmForm, setPmForm] = useState<PmForm>(() => emptyPmForm(today));
  const [pmSaving, setPmSaving] = useState(false);
  const [openPmDialog, setOpenPmDialog] = useState(false);
  const [assets, setAssets] = useState<any[]>([]);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const d: any = await api.post('maintenance/todos/search', {
        page: 1,
        pageSize: 500
      });
      setItems(d?.content ?? []);
    } finally {
      setLoading(false);
    }
  }, []);

  const loadAgenda = useCallback(async (y: number, m: number) => {
    try {
      const d: any = await api.get(`agenda/month?year=${y}&month=${m + 1}`);
      setAgenda(d?.items ?? []);
    } catch {
      setAgenda([]);
    }
  }, []);

  useEffect(() => {
    load();
    api.get('assets/public/list').then(setAssets).catch(() => setAssets([]));
  }, [load]);

  useEffect(() => {
    loadAgenda(cursor.y, cursor.m);
  }, [cursor, loadAgenda]);

  /** Event FullCalendar: PM, WO, Request (Corrective/Support/Preventive), dan To Do. */
  const events = useMemo(() => {
    const out: any[] = [];
    agenda.forEach((a) => {
      if (a.kind === 'PM') {
        out.push({
          id: `pm-${a.id}`,
          title: `PM: ${a.title}`,
          start: a.startDate,
          end: a.endDate ? toYMD(new Date(new Date(a.endDate).getTime() + 86400000)) : a.startDate,
          allDay: true,
          backgroundColor: 'rgba(234, 88, 12, 0.18)',
          borderColor: '#ea580c',
          textColor: '#9a3412',
          editable: false,
          extendedProps: { agenda: a }
        });
      } else if (a.kind === 'WO') {
        out.push({
          id: `wo-${a.id}`,
          title: `WO: ${a.title}`,
          start: a.startDate,
          end: a.endDate ? toYMD(new Date(new Date(a.endDate).getTime() + 86400000)) : a.startDate,
          allDay: true,
          backgroundColor: 'rgba(2, 132, 199, 0.18)',
          borderColor: '#0284c7',
          textColor: '#0369a1',
          editable: false,
          extendedProps: { agenda: a }
        });
      } else if (a.kind === 'REQUEST') {
        const isCorrective = a.type === 'CORRECTIVE';
        const isSupport = a.type === 'SUPPORT';
        out.push({
          id: `req-${a.id}`,
          title: `${isCorrective ? 'Corrective' : isSupport ? 'Support' : 'Preventive Req'}: ${a.title}`,
          start: a.startDate,
          end: a.endDate ? toYMD(new Date(new Date(a.endDate).getTime() + 86400000)) : a.startDate,
          allDay: true,
          backgroundColor: isCorrective
            ? 'rgba(220, 20, 60, 0.16)'
            : isSupport
            ? 'rgba(99, 102, 241, 0.16)'
            : 'rgba(234, 88, 12, 0.16)',
          borderColor: isCorrective ? '#dc143c' : isSupport ? '#6366f1' : '#ea580c',
          textColor: isCorrective ? '#991b1b' : isSupport ? '#4338ca' : '#9a3412',
          editable: false,
          extendedProps: { agenda: a }
        });
      }
    });

    items.forEach((t) => {
      const start = todoDate(t, 'startDate');
      if (!start) return;
      const end = todoDate(t, 'endDate') || start;
      const cat = toCategory(t.category);
      out.push({
        id: `todo-${t.id}`,
        title: t.uraian,
        start,
        end: toYMD(new Date(new Date(end).getTime() + 86400000)),
        allDay: true,
        backgroundColor: CATEGORY_COLOR[cat],
        borderColor: CATEGORY_BORDER[cat],
        textColor: '#14532D',
        editable: true,
        extendedProps: { todo: t, category: cat }
      });
    });
    return out;
  }, [agenda, items]);

  const dayAgenda = useMemo(
    () =>
      agenda.filter((a) => {
        const s = a.startDate;
        const e = a.endDate || s;
        return !!s && s <= selected && selected <= e;
      }),
    [agenda, selected]
  );

  const dayTodos = useMemo(
    () =>
      items.filter((t) => {
        const s = todoDate(t, 'startDate');
        const e = todoDate(t, 'endDate') || s;
        return !!s && s <= selected && selected <= e;
      }),
    [items, selected]
  );

  const goTo = useCallback((action: 'prev' | 'next' | 'today') => {
    const cal = calendarRef.current;
    if (!cal) return;
    const api2 = cal.getApi();
    if (action === 'prev') api2.prev();
    else if (action === 'next') api2.next();
    else api2.today();
    setCursor({ y: api2.getDate().getFullYear(), m: api2.getDate().getMonth() });
  }, []);

  const pickDate = useCallback((date: string) => {
    setSelected(date);
    setForm((f) => ({ ...f, startDate: date, endDate: date }));
  }, []);

  const resetForm = useCallback(() => {
    setForm(emptyTodoForm(selected));
    setEditingId(null);
  }, [selected]);

  const submit = async () => {
    if (!form.uraian.trim()) return;
    setSaving(true);
    try {
      const payload = {
        uraian: form.uraian,
        pic: form.pic,
        note: form.note,
        startDate: form.startDate,
        endDate: form.endDate,
        dueDate: form.endDate,
        category: form.category
      };
      if (editingId) await api.patch(`maintenance/todos/${editingId}`, payload);
      else await api.post('maintenance/todos', payload);
      resetForm();
      await load();
      await loadAgenda(cursor.y, cursor.m);
    } finally {
      setSaving(false);
    }
  };

  const startEdit = (r: TodoItem) => {
    setEditingId(r.id);
    setForm({
      uraian: r.uraian,
      pic: r.pic || '',
      note: r.note || '',
      startDate: todoDate(r, 'startDate'),
      endDate: todoDate(r, 'endDate'),
      category: toCategory(r.category)
    });
    setOpenAgendaDialog(true);
  };

  const submitPm = async () => {
    if (!pmForm.name.trim()) return;
    setPmSaving(true);
    try {
      const dueDate = pmForm.dueDate ? new Date(pmForm.dueDate).toISOString() : undefined;
      const payload: any = {
        name: pmForm.name,
        title: pmForm.name,
        description: pmForm.description,
        dueDate,
        frequencyDays: Number(pmForm.frequencyDays) || 30,
        priority: 'MEDIUM',
        estimatedDuration: 60
      };
      if (pmForm.assetId) payload.asset = { id: Number(pmForm.assetId) };
      await api.post('preventive-maintenances', payload);
      setOpenPmDialog(false);
      setPmForm(emptyPmForm(today));
      await loadAgenda(cursor.y, cursor.m);
    } catch (e) {
      console.error('Gagal menyimpan Preventive Maintenance:', e);
    } finally {
      setPmSaving(false);
    }
  };

  const toggle = async (r: TodoItem) => {
    await api.patch(`maintenance/todos/${r.id}`, { status: r.status === 'DONE' ? 'OPEN' : 'DONE' });
    await load();
  };

  const remove = async (id: number) => {
    if (!window.confirm('Hapus item ini?')) return;
    await api.deletes(`maintenance/todos/${id}`);
    if (editingId === id) resetForm();
    await load();
    await loadAgenda(cursor.y, cursor.m);
  };

  return {
    calendarRef,
    items,
    agenda,
    loading,
    cursor,
    selected,
    events,
    dayAgenda,
    dayTodos,
    form,
    setForm,
    editingId,
    saving,
    openAgendaDialog,
    setOpenAgendaDialog,
    pmForm,
    setPmForm,
    pmSaving,
    openPmDialog,
    setOpenPmDialog,
    assets,
    load,
    loadAgenda,
    goTo,
    pickDate,
    resetForm,
    submit,
    startEdit,
    submitPm,
    toggle,
    remove
  };
}
