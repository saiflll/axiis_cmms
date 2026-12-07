import { useCallback,  useEffect, useMemo, useState } from 'react';
import { Helmet } from 'react-helmet-async';
import {
  Alert,
  Box,
  Card,
  IconButton,
  Stack,
  Tab,
  Tabs,
  Tooltip,
  Typography
} from '@mui/material';
import {
  FolderTab,
  FolderTabCard,
  FolderTabs,
  FolderTabsContainer
} from 'src/components/FolderTabs';
import AssignmentTurnedInTwoToneIcon from '@mui/icons-material/AssignmentTurnedInTwoTone';
import { useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { createColumnHelper } from '@tanstack/react-table';
import api from 'src/utils/api';
import CustomDatagrid2, {
  CustomDatagridColumn2
} from '../components/CustomDatagrid2';
import { PublicRequestFilterBar } from './components/PublicRequestFilterBar';

import { PillarBadge, SignalPriority, StatusDot } from '../WorkOrders/WOVisuals';
import useTableState from '../../../hooks/useTableState';
import type { SearchCriteria } from '../../../models/owns/page';
import { PR_STATUS_VISUAL, PR_URGENCY_LABEL } from './constants';
import type { PublicRequestRow } from './constants';
import useTitle from 'src/hooks/useTitle';

const columnHelper = createColumnHelper<PublicRequestRow>();

export default function PublicRequests() {
  const { t }: { t: any } = useTranslation();
  const navigate = useNavigate();

  const [rows, setRows] = useState<PublicRequestRow[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [users, setUsers] = useState<any[]>([]);
  const [filters, setFilters] = useState({
    query: '',
    status: '',
    type: '',
    urgency: '',
    dateFrom: '',
    dateTo: ''
  });

  useTitle(t('requests') || 'Request');

  useEffect(() => {
    api
      .get('users/mini')
      .then(setUsers)
      .catch(() => setUsers([]));
  }, []);

  const picName = useCallback(
    (id?: number | null) => {
      if (!id) return '-';
      const u = users.find((x: any) => x.id === id);
      return u ? `${u.firstName} ${u.lastName}` : '-';
    },
    [users]
  );

  const [criteria, setCriteria] = useState<SearchCriteria>({
    filterFields: [],
    pageSize: 10,
    pageNum: 0,
    direction: 'DESC',
    sortField: 'createdAt'
  });

  const fieldMapping: Record<string, string> = {
    customId: 'customId',
    type: 'type',
    requesterName: 'requesterName',
    urgency: 'urgency',
    status: 'status',
    assetName: 'assetName',
    createdAt: 'createdAt',
    updatedAt: 'updatedAt'
  };

  const {
    sorting,
    setSorting,
    pagination,
    setPagination,
    columnOrder,
    setColumnOrder,
    columnSizing,
    setColumnSizing,
    columnVisibility,
    setColumnVisibility,
    pinnedColumns,
    setPinnedColumns
  } = useTableState({
    prefix: 'public-requests',
    initialSorting: [{ id: 'createdAt', desc: true }],
    initialPagination: { pageSize: 10, pageIndex: 0 },
    setCriteria,
    fieldMapping
  });

  const load = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const body: any = {
        page: (criteria.pageNum ?? 0) + 1,
        pageSize: criteria.pageSize,
        sortField: criteria.sortField || 'createdAt',
        direction: criteria.direction || 'DESC'
      };
      if (filters.query) body.query = filters.query;
      if (filters.status) body.status = filters.status;
      if (filters.type) body.type = filters.type;
      if (filters.urgency) body.urgency = filters.urgency;
      if (filters.dateFrom) body.dateFrom = filters.dateFrom;
      if (filters.dateTo) body.dateTo = filters.dateTo;
      const data: any = await api.post('public-requests/search', body);
      setRows(data.content || []);
      setTotal(data.totalElements ?? 0);
    } catch (e: any) {
      setError(e?.message || 'Gagal memuat data');
    } finally {
      setLoading(false);
    }
  }, [criteria, filters]);

  useEffect(() => {
    load();
  }, [load]);

  const columns: CustomDatagridColumn2<PublicRequestRow>[] = useMemo(
    () => [
      columnHelper.accessor('customId', {
        id: 'customId',
        header: () => t('id'),
        cell: (info) => (
          <Typography
            variant="body2"
            sx={{ fontFamily: 'monospace', fontWeight: 700 }}
          >
            {info.getValue() || '-'}
          </Typography>
        ),
        size: 85
      }),
      // Type: satu huruf dalam lingkaran warna signature pilar.
      columnHelper.accessor('type', {
        id: 'type',
        header: () => t('type'),
        cell: (info) => <PillarBadge woType={info.getValue()} size={22} />,
        size: 56
      }),
      columnHelper.accessor('requesterName', {
        id: 'requesterName',
        header: () => t('requester'),
        cell: (info) => (
          <Box>
            <Typography variant="body2" sx={{ fontWeight: 600 }}>
              {info.getValue() || '-'}
            </Typography>
            {(info.row.original.requesterDept ||
              info.row.original.requesterPosition) && (
              <Typography variant="caption" color="text.secondary">
                {[
                  info.row.original.requesterPosition,
                  info.row.original.requesterDept
                ]
                  .filter(Boolean)
                  .join(' • ')}
              </Typography>
            )}
          </Box>
        ),
        size: 150
      }),
      columnHelper.accessor('assetName', {
        id: 'assetName',
        header: () => t('asset'),
        cell: (info) => info.getValue() || '-',
        size: 120
      }),
      columnHelper.accessor('description', {
        id: 'description',
        header: () => t('description'),
        cell: (info) => {
          const v = info.getValue() || '';
          return (
            <Typography
              variant="body2"
              sx={{
                maxWidth: 235,
                overflow: 'hidden',
                textOverflow: 'ellipsis',
                whiteSpace: 'nowrap'
              }}
            >
              {v.length > 70 ? `${v.substring(0, 70)}…` : v || '-'}
            </Typography>
          );
        },
        size: 235
      }),
      columnHelper.accessor('urgency', {
        id: 'urgency',
        header: () => t('urgency'),
        cell: (info) => (
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.8 }}>
            <SignalPriority
              priority={
                info.getValue() === 'KRITIS'
                  ? 'HIGH'
                  : info.getValue() === 'MENDESAK'
                  ? 'MEDIUM'
                  : 'NONE'
              }
            />
            <Typography variant="body2">
              {PR_URGENCY_LABEL[info.getValue()] || info.getValue()}
            </Typography>
          </Box>
        ),
        size: 105
      }),
      columnHelper.display({
        id: 'pic',
        header: () => t('assigned_to'),
        cell: (info) => picName(info.row.original.assignedTo),
        size: 125
      }),
      // Status: hanya bulat berwarna. Keterangan muncul saat hover/klik.
      columnHelper.accessor('status', {
        id: 'status',
        header: () => t('status'),
        cell: (info) => (
          <Tooltip title={info.getValue()}>
            <Box sx={{ display: 'inline-flex', alignItems: 'center' }}>
              <StatusDot
                status={PR_STATUS_VISUAL[info.getValue()] || 'PENDING'}
                size={14}
              />
            </Box>
          </Tooltip>
        ),
        size: 58
      }),
      // Dokumen TTD Pemohon
      columnHelper.display({
        id: 'signedDoc',
        header: () => 'TTD',
        cell: (info) =>
          info.row.original.signedDocUrl ? (
            <Tooltip title="Dokumen Ber-TTD Atasan Tersedia (Klik untuk membuka)">
              <IconButton
                size="small"
                color="success"
                component="a"
                href={info.row.original.signedDocUrl}
                target="_blank"
                rel="noreferrer"
                onClick={(e) => e.stopPropagation()}
              >
                <AssignmentTurnedInTwoToneIcon fontSize="small" />
              </IconButton>
            </Tooltip>
          ) : (
            <Typography variant="body2" color="text.disabled">
              -
            </Typography>
          ),
        size: 48,
        enableSorting: false
      }),
      columnHelper.accessor('createdAt', {
        id: 'createdAt',
        header: () => t('created_at_short') || 'Created',
        cell: (info) =>
          new Date(info.getValue()).toLocaleDateString('id-ID', {
            day: '2-digit',
            month: 'short',
            year: 'numeric'
          }),
        size: 112
      })
    ],
    [t, picName]
  );

  const activeFilters = Object.entries(filters).filter(([, v]) => v).length;

  return (
    <Box sx={{ p: { xs: 2, md: 3 } }}>
      <Helmet>
        <title>{t('requests') || 'Request'}</title>
      </Helmet>
      {error && (
        <Alert severity="error" sx={{ mb: 2 }}>
          {error}
        </Alert>
      )}

      <FolderTabsContainer sx={{ mb: 0, flexWrap: 'wrap', rowGap: 1 }}>
        <FolderTabs
          value="ALL"
          onChange={() => {}}
        >
          <FolderTab label="Semua Request" value="ALL" />
        </FolderTabs>
          <PublicRequestFilterBar
            values={filters}
            onChange={setFilters}
            onReset={() =>
              setFilters({
                query: '',
                status: '',
                type: '',
                urgency: '',
                dateFrom: '',
                dateTo: ''
              })
            }
            totalElements={total}
          />
      </FolderTabsContainer>

        <FolderTabCard sx={{ py: 2, display: 'flex', flexDirection: 'column' }}>
          <Box sx={{ width: '98%', alignSelf: 'center' }}>
            <CustomDatagrid2
              columns={columns}
              data={rows}
              loading={loading}
              pagination={pagination}
              onPaginationChange={setPagination}
              totalRows={total}
              pageSizeOptions={[10, 20, 50]}
              sorting={sorting}
              onSortingChange={setSorting}
              columnOrder={columnOrder}
              onColumnOrderChange={setColumnOrder}
              columnSizing={columnSizing}
              onColumnSizingChange={setColumnSizing}
              columnVisibility={columnVisibility}
              onColumnVisibilityChange={setColumnVisibility}
              onRowClick={(row) => navigate(`/app/requests/${row.id}`)}
              fit
              noRowsMessage={t('noRows.publicRequest.message')}
              noRowsAction={t('noRows.publicRequest.action')}
              enableColumnReordering
              enableColumnResizing
              pinnedColumns={pinnedColumns}
              onPinnedColumnsChange={setPinnedColumns}
            />
          </Box>
        </FolderTabCard>
    </Box>
  );
}
