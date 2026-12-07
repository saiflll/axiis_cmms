/** Tipe data halaman Date (Todos). */

export type TodoCategory = 'INTERNAL' | 'WORK_ORDER';

export interface TodoItem {
  id: number;
  uraian: string;
  status: string;
  pic?: string;
  dueDate?: string;
  note?: string;
  startDate?: string;
  endDate?: string;
  category?: TodoCategory;
}

export interface AgendaItem {
  id: number;
  kind: 'PM' | 'TODO' | 'WO' | 'REQUEST';
  title: string;
  notes?: string;
  pic?: string;
  startDate: string;
  endDate: string;
  dueDate?: string;
  assetName?: string;
  pmId?: number;
  frequencyDays?: number;
  priority?: number;
  type?: string;
  status?: string;
}

export type TodoForm = {
  uraian: string;
  pic: string;
  note: string;
  startDate: string;
  endDate: string;
  category: TodoCategory;
};

export type PmForm = {
  name: string;
  description: string;
  dueDate: string;
  frequencyDays: string;
  assetId: string;
};

export type Cursor = { y: number; m: number };
