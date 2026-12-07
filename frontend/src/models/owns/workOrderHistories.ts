import User, { users } from './user';

export default interface WorkOrderHistory {
  id: number;
  user: User;
  name: string;
  createdAt: string;
  // Riwayat perubahan status (dari wo_status_history).
  action?: string;
  fromStatus?: number | null;
  toStatus?: number | null;
  changedBy?: number | null;
  note?: string | null;
  source?: 'STATUS' | 'ACTION';
}

export const workOrderHistories: WorkOrderHistory[] = [
  {
    id: 75,
    user: users[1],
    name: 'fhgskd',
    createdAt: 'fdsdfvac'
  },
  {
    id: 421,
    user: users[0],
    name: 'gjhgaf fahgdhabf fagk',
    createdAt: 'fdsdfvac'
  }
];
