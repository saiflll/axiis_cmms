import {
  TODO_LINE_BORDER,
  TODO_LINE_COLOR,
  WO_TODO_LINE_BORDER,
  WO_TODO_LINE_COLOR
} from 'src/utils/calendarColors';
import { pillarColor } from 'src/utils/pillars';
import { ymd } from 'src/utils/dateFormat';
import type { TodoCategory, TodoItem } from './types';

export const CATEGORY_LABEL: Record<TodoCategory, string> = {
  INTERNAL: 'Agenda Internal',
  WORK_ORDER: 'Agenda Work Order'
};

export const CATEGORY_COLOR: Record<TodoCategory, string> = {
  INTERNAL: TODO_LINE_COLOR,
  WORK_ORDER: WO_TODO_LINE_COLOR
};

export const CATEGORY_BORDER: Record<TodoCategory, string> = {
  INTERNAL: TODO_LINE_BORDER,
  WORK_ORDER: WO_TODO_LINE_BORDER
};

export const PREVENTIVE_COLOR = pillarColor('PREVENTIVE');

/** Tanggal mulai/selesai todo, aman untuk data lama yang hanya punya dueDate. */
export const todoDate = (t: TodoItem, key: 'startDate' | 'endDate') =>
  ymd(t[key] || t.dueDate);

export const toCategory = (value?: string): TodoCategory =>
  value === 'WORK_ORDER' ? 'WORK_ORDER' : 'INTERNAL';
