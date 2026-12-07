import { useState, useEffect, useCallback } from 'react';
import { Stomp } from '@stomp/stompjs';
import SockJS from 'sockjs-client';
import { apiUrl } from 'src/config';
import api from 'src/utils/api';
import useAuth from './useAuth';

interface UseExportReturn {
  exportEntity: (entity: ExportEntityType) => Promise<void>;
  loadingExport: Record<ExportEntityType, boolean>;
}

export type ExportEntityType =
  | 'work-orders'
  | 'assets'
  | 'locations'
  | 'parts'
  | 'meters'
  | 'preventive-maintenances'
  | 'costs-times'
  | 'part-transactions';

const basePath = 'export';

/**
 * Hook export data.
 *
 * Backend `GET /export/{entity}` mengembalikan file CSV secara langsung,
 * jadi jalur utama adalah HTTP biasa (tanpa WebSocket). Jalur STOMP hanya
 * dipakai bila server mengaktifkan push notifikasi (WS_ENABLED=true).
 */
export const useExport = (): UseExportReturn => {
  const [loadingExport, setLoadingExport] = useState<
    Record<ExportEntityType, boolean>
  >({
    'work-orders': false,
    assets: false,
    locations: false,
    parts: false,
    meters: false,
    'preventive-maintenances': false,
    'costs-times': false,
    'part-transactions': false
  });
  const [stompClient, setStompClient] = useState(null);
  const { user } = useAuth();

  useEffect(() => {
    const wsEnabled =
      (window as any).__RUNTIME_CONFIG__?.WS_ENABLED === 'true';
    if (!wsEnabled) {
      return;
    }
    const socket = new SockJS(`${apiUrl}ws`);
    const client = Stomp.over(socket);
    client.connect({ token: localStorage.getItem('accessToken') }, () => {
      setStompClient(client);
    });

    return () => {
      if (client) {
        client.disconnect();
      }
    };
  }, []);

  // Unduh file dari response blob (jalur HTTP biasa).
  const downloadBlob = useCallback(async (entity: ExportEntityType) => {
    const res = await fetch(`${apiUrl}${basePath}/${entity}`, {
      method: 'GET',
      headers: {
        Authorization: `Bearer ${localStorage.getItem('accessToken')}`
      }
    });
    if (!res.ok) {
      const text = await res.text();
      throw new Error(
        text ? JSON.parse(text)?.message || text : `Export ${entity} gagal`
      );
    }
    const blob = await res.blob();
    const cd = res.headers.get('content-disposition') || '';
    const match = /filename="?([^";]+)"?/i.exec(cd);
    const filename = match ? match[1] : `${entity}.csv`;
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(url);
  }, []);

  const exportEntity = useCallback(
    async (entity: ExportEntityType): Promise<void> => {
      setLoadingExport((prev) => ({ ...prev, [entity]: true }));
      try {
        // Jalur langsung: backend mengembalikan CSV, unduh sebagai file.
        if (!stompClient) {
          await downloadBlob(entity);
          return;
        }
        // Jalur STOMP (server dengan push notifikasi).
        await new Promise<void>((resolve, reject) => {
          const uuid = crypto.randomUUID();
          const subscription = stompClient.subscribe(
            `/user/${user.email}/exports/${uuid}`,
            function (message) {
              try {
                const url = message.body;
                if (url.includes('error:')) reject(new Error(url));
                else {
                  window.open(url, '_blank');
                  resolve();
                }
              } catch (error) {
                reject(error);
              } finally {
                subscription.unsubscribe();
              }
            }
          );
          if (!subscription) {
            reject(new Error('Failed to subscribe to WebSocket topic'));
            return;
          }
          api
            .get<{ success: boolean; message: string }>(
              `${basePath}/${entity}?uuid=${uuid}`
            )
            .catch((error) => {
              subscription.unsubscribe();
              reject(error);
            });
        });
      } finally {
        setLoadingExport((prev) => ({ ...prev, [entity]: false }));
      }
    },
    [stompClient, user.email, downloadBlob]
  );

  return {
    exportEntity,
    loadingExport
  };
};

export default useExport;
