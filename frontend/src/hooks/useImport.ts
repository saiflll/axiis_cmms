import { useState, useEffect, useCallback } from 'react';
import { Stomp } from '@stomp/stompjs';
import SockJS from 'sockjs-client';
import { apiUrl } from 'src/config';
import api from 'src/utils/api';
import useAuth from './useAuth';

interface UseImportReturn {
  importEntity: (entity: EntityType, payload: any[]) => Promise<ImportResponse>;
  loadingImport: boolean;
}

export type EntityType =
  | 'work-orders'
  | 'assets'
  | 'locations'
  | 'parts'
  | 'meters'
  | 'preventive-maintenances';

export interface ImportResponse {
  success: boolean;
  created: number;
  updated: number;
  message?: string;
}

const basePath = 'import';

/**
 * Hook import data.
 *
 * Backend `POST /import/{entity}` memproses payload dan mengembalikan hasil
 * secara langsung, sehingga jalur utama adalah HTTP biasa. Jalur STOMP hanya
 * dipakai bila server mengaktifkan push notifikasi (WS_ENABLED=true).
 */
export const useImport = (): UseImportReturn => {
  const [loadingImport, setLoadingImport] = useState<boolean>(false);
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

  const importEntity = useCallback(
    async (entity: EntityType, payload: any[]): Promise<ImportResponse> => {
      setLoadingImport(true);
      try {
        // Jalur langsung: backend memproses & mengembalikan hasil.
        if (!stompClient) {
          const res = await api.post<ImportResponse>(
            `${basePath}/${entity}`,
            payload
          );
          return { created: 0, updated: 0, ...res };
        }
        // Jalur STOMP.
        return await new Promise<ImportResponse>((resolve, reject) => {
          const uuid = crypto.randomUUID();
          const subscription = stompClient.subscribe(
            `/user/${user.email}/imports/${uuid}`,
            function (message) {
              try {
                const response = JSON.parse(message.body);
                if (typeof response === 'string' && response.includes('error:')) {
                  reject(
                    new Error(
                      response.split('error: ')[1] || 'Import failed'
                    )
                  );
                } else {
                  resolve(response as ImportResponse);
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
            .post<ImportResponse>(`${basePath}/${entity}?uuid=${uuid}`, payload)
            .catch((error) => {
              subscription.unsubscribe();
              reject(error);
            });
        });
      } finally {
        setLoadingImport(false);
      }
    },
    [stompClient, user.email]
  );

  return {
    importEntity,
    loadingImport
  };
};

export default useImport;
