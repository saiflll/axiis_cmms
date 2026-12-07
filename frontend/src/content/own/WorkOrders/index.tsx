import { Helmet } from 'react-helmet-async';
import {
  Box,
  Button,
  Card,
  CircularProgress,
  debounce,
  Dialog,
  DialogContent,
  DialogTitle,
  Divider,
  Drawer,
  IconButton,
  Menu,
  MenuItem,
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
import { useTranslation } from 'react-i18next';
import {
  getCustomFieldsIFields,
  getCustomFieldsRequiredShape,
  IField
} from '../type';
import WorkOrder from '../../../models/owns/workOrder';
import * as React from 'react';
import {
  ChangeEvent,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState
} from 'react';
import CustomDatagrid2, {
  CustomDatagridColumn2
} from '../components/CustomDatagrid2';
import { createColumnHelper } from '@tanstack/react-table';
import AddTwoToneIcon from '@mui/icons-material/AddTwoTone';
import Form from '../components/form';
import UserAvatars from '../components/display/UserAvatars';
import * as Yup from 'yup';
import { isNumeric } from '../../../utils/validators';
import WorkOrderDetails from './Details/WorkOrderDetails';
import { useNavigate, useParams, useSearchParams } from 'react-router-dom';
import {
  formatCustomFields,
  formatSelect,
  formatSelectMultiple
} from '../../../utils/formatters';
import {
  addWorkOrder,
  deleteWorkOrder,
  editWorkOrder,
  getSingleWorkOrder,
  getWorkOrders
} from '../../../slices/workOrder';
import { getUsersMini } from '../../../slices/user';
import { CustomSnackBarContext } from '../../../contexts/CustomSnackBarContext';
import { useDispatch, useSelector } from '../../../store';
import { SignalPriority, PillarBadge, StatusDot } from './WOVisuals';
import PriorityWrapper from '../components/display/PriorityWrapper';
import { patchTasksOfWorkOrder } from '../../../slices/task';
import { CompanySettingsContext } from '../../../contexts/CompanySettingsContext';
import useAuth from '../../../hooks/useAuth';
import { useLicenseEntitlement } from '../../../hooks/useLicenseEntitlement';
import { getWOBaseValues } from '../../../utils/woBase';
import { PermissionEntity } from '../../../models/owns/role';
import ConfirmDialog from '../components/feedback/ConfirmDialog';
import {
  fireGa4Event,
  getImageAndFiles,
  handleFileUpload,
  onSearchQueryChange
} from '../../../utils/overall';
import { getSingleLocation } from '../../../slices/location';
import { getSingleAsset } from '../../../slices/asset';
import { dayDiff } from '../../../utils/dates';
import { FilterField, SearchCriteria } from '../../../models/owns/page';
import { loadFilterFields, saveFilterFields } from '../../../utils/filter';
import WorkOrderCalendar from './Calendar';
import { WOFilterBar, WOFilterValues } from './WOFilterBar';
import MoreVertTwoToneIcon from '@mui/icons-material/MoreVertTwoTone';
import _ from 'lodash';
import { PlanFeature } from '../../../models/owns/subscriptionPlan';
import { getPreventiveMaintenanceUrl } from 'src/utils/urlPaths';
import { getErrorMessage } from '../../../utils/api';
import SplitButton from '../components/controls/SplitButton';
import useTableState from '../../../hooks/useTableState';
import { ExportEntityType, useExport } from '../../../hooks/useExport';
import { getCustomFields } from '../../../slices/customField';
import { CustomFieldEntityType } from '../../../models/owns/customField';
import { randomInt } from '../../../utils/generators';
import type { Paths } from 'type-fest';
import { PILLARS } from '../../../utils/pillars';
import useTitle from 'src/hooks/useTitle';

const fieldMapping: Record<string, string> = {
  customId: 'customId',
  status: 'status',
  type: 'woType',
  title: 'title',
  priority: 'priority',
  assignedTo: 'assignedTo',
  asset: 'asset',
  dueDate: 'dueDate',
  createdAt: 'createdAt',
  updatedAt: 'updatedAt'
};
const normalizeFields = (fields: FilterField[]) =>
  [...fields]
    .sort((a, b) => a.field.localeCompare(b.field))
    .map((f) => ({ ...f, values: f.values ? [...f.values].sort() : f.values }));

const FILTERS_STORAGE_KEY = 'workOrder_filters_v2';
const DEFAULT_FILTER_FIELDS: FilterField[] = [
  { field: 'archived', operation: 'eq', value: false }
];

const QUERY_SEARCH_FIELDS = new Set<Paths<WorkOrder>>([
  'title',
  'description',
  'feedback',
  'customId',
  'customFieldValues.value'
]);

const getInitialFilterFields = (): FilterField[] => DEFAULT_FILTER_FIELDS;
function WorkOrders() {
  const { t }: { t: any } = useTranslation();
  const [currentTab, setCurrentTab] = useState<string>('list');
  const { workOrders, loadingGet, singleWorkOrder } = useSelector(
    (state) => state.workOrders
  );
  const { exportEntity, loadingExport } = useExport();
  const [searchParams, setSearchParams] = useSearchParams();
  const locationParam = searchParams.get('location');
  const viewParam = searchParams.get('view');
  const assetParam = searchParams.get('asset');
  const dispatch = useDispatch();
  const {
    hasViewPermission,
    hasViewOtherPermission,
    hasCreatePermission,
    hasFeature,
    user
  } = useAuth();
  const {
    uploadFiles,
    getWOFieldsAndShapes,
    getFormattedDate,
    getUserNameById
  } = useContext(CompanySettingsContext);
  const hasResourcePlanningEntitlement =
    useLicenseEntitlement('RESOURCE_PLANNING');
  const tabs: {
    value: string;
    label: string;
    disabled?: boolean;
    hidden?: boolean;
    requiresUpgrade?: boolean;
  }[] = [
    { value: 'list', label: 'Tabel (List View)', disabled: false },
    {
      value: 'calendar',
      label: 'Kalender (Calendar View)',
      disabled: !hasViewPermission(PermissionEntity.WORK_ORDERS)
    }
  ];
  const handleTabsChange = (_event: ChangeEvent<{}>, value: string): void => {
    setCurrentTab(value);
    const newParams = new URLSearchParams(searchParams);
    if (value === 'list') {
      newParams.delete('view');
    } else {
      newParams.set('view', value);
    }
    setSearchParams(newParams);
  };
  const [openAddModal, setOpenAddModal] = useState<boolean>(false);
  const [openDiscardDialog, setOpenDiscardDialog] = useState<boolean>(false);
  const [isFormDirty, setIsFormDirty] = useState<boolean>(false);
  const [copyWorkOrderData, setCopyWorkOrderData] = useState<WorkOrder | null>(
    null
  );
  const [openUpdateModal, setOpenUpdateModal] = useState<boolean>(false);
  const [openDrawer, setOpenDrawer] = useState<boolean>(false);
  const [openFilterDrawer, setOpenFilterDrawer] = useState<boolean>(false);
  const [calendarRefreshTrigger, setCalendarRefreshTrigger] = useState<number>(0);
  const { workOrderId } = useParams();
  const { showSnackBar } = useContext(CustomSnackBarContext);
  const [currentWorkOrder, setCurrentWorkOrder] = useState<WorkOrder>();
  const [openDelete, setOpenDelete] = useState<boolean>(false);
  const { tasksByWorkOrder } = useSelector((state) => state.tasks);
  const { locations, locationsHierarchy } = useSelector(
    (state) => state.locations
  );
  const { assetInfos } = useSelector((state) => state.assets);
  const [initialDueDate, setInitialDueDate] = useState<Date>(null);
  const locationParamObject =
    locations?.content?.find(
      (location) => location?.id === Number(locationParam)
    ) ||
    locationsHierarchy?.find(
      (location) => location?.id === Number(locationParam)
    );
  const assetParamObject = assetInfos[assetParam]?.asset;
  const activeWorkOrder = currentWorkOrder ?? singleWorkOrder;
  const tasks = tasksByWorkOrder[activeWorkOrder?.id] ?? [];
  const [openDrawerFromUrl, setOpenDrawerFromUrl] = useState<boolean>(false);
  const [openDrawerForSingleWO, setOpenDrawerForSingleWO] =
    useState<boolean>(false);

  // Use the table state hook for TanStack Table
  const initialCriteria: SearchCriteria = {
    filterFields: getInitialFilterFields(),
    pageSize: 10,
    pageNum: 0,
    direction: 'DESC'
  };
  const [criteria, setCriteria] = useState<SearchCriteria>({
    ...initialCriteria,
    sortField: 'updatedAt',
    direction: 'DESC'
  });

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
    prefix: 'workOrder',
    initialSorting: [{ id: 'updatedAt', desc: true }],
    initialPagination: {
      pageSize: initialCriteria.pageSize,
      pageIndex: initialCriteria.pageNum
    },
    setCriteria,
    fieldMapping
  });
  const [anchorEl, setAnchorEl] = React.useState<null | HTMLElement>(null);
  const openMenu = Boolean(anchorEl);
  const navigate = useNavigate();
  const { customFields } = useSelector((state) => state.customFields);
  const handleOpenMenu = (event: React.MouseEvent<HTMLButtonElement>) => {
    setAnchorEl(event.currentTarget);
  };
  const handleCloseMenu = () => {
    setAnchorEl(null);
  };
  const handleDelete = (id: number) => {
    dispatch(deleteWorkOrder(id)).then(onDeleteSuccess).catch(onDeleteFailure);
    setOpenDelete(false);
  };
  const handleCopyWorkOrder = (workOrder: WorkOrder) => {
    setCopyWorkOrderData(workOrder);
    setOpenAddModal(true);
  };
  const handleOpenUpdate = (id: number) => {
    // important if there were actions like edit
    if (currentWorkOrder?.id !== id) {
      const found =
        workOrders?.content?.find((workOrder) => workOrder?.id === id) ??
        (singleWorkOrder?.id === id ? singleWorkOrder : null);
      if (found) setCurrentWorkOrder(found);
    }
    setOpenUpdateModal(true);
  };
  const handleOpenDelete = (id: number) => {
    if (currentWorkOrder?.id !== id) {
      const found =
        workOrders?.content?.find((workOrder) => workOrder?.id === id) ??
        (singleWorkOrder?.id === id ? singleWorkOrder : null);
      if (found) setCurrentWorkOrder(found);
    }
    setOpenDelete(true);
    setOpenDrawer(false);
  };
  const handleOpenDrawer = (workOrder: WorkOrder) => {
    setCurrentWorkOrder(workOrder);
    window.history.replaceState(
      null,
      'WorkOrder details',
      `/app/work-orders/${workOrder.id}`
    );
    setOpenDrawer(true);
  };

  const handleOpenDetails = (id: number) => {
    const foundWorkOrder = workOrders?.content?.find(
      (workOrder) => workOrder?.id === id
    );
    if (foundWorkOrder) {
      handleOpenDrawer(foundWorkOrder);
    } else {
      setOpenDrawerFromUrl(false);
      setOpenDrawerForSingleWO(true);
      dispatch(getSingleWorkOrder(id));
    }
  };
  const handleCloseDetails = () => {
    window.history.replaceState(null, 'WorkOrder', `/app/work-orders`);
    setOpenDrawer(false);
    setOpenDrawerForSingleWO(false);
  };
  const handleCloseFilterDrawer = () => setOpenFilterDrawer(false);
  useTitle(t('work_orders'));

  const [filterValues, setFilterValues] = useState<WOFilterValues>({
    query: '',
    status: '',
    priority: '',
    woType: ''
  });

  const handleWOFilterChange = (newValues: WOFilterValues) => {
    setFilterValues(newValues);
    setCriteria((prev) => ({
      ...prev,
      pageNum: 0,
      filterFields: [
        { field: 'archived', operation: 'eq' as const, value: false },
        ...(newValues.status ? [{ field: 'status', operation: 'eq' as const, value: newValues.status }] : []),
        ...(newValues.priority ? [{ field: 'priority', operation: 'eq' as const, value: newValues.priority }] : []),
        ...(newValues.woType ? [{ field: 'woType', operation: 'eq' as const, value: newValues.woType }] : []),
        ...(newValues.query ? [{ field: 'query', operation: 'cn' as const, value: newValues.query }] : [])
      ]
    }));
    setCalendarRefreshTrigger((t) => t + 1);
  };

  const handleResetFilters = () => {
    setFilterValues({ query: '', status: '', priority: '', woType: '' });
    setCriteria((prev) => ({
      ...prev,
      pageNum: 0,
      filterFields: [{ field: 'archived', operation: 'eq' as const, value: false }]
    }));
    setCalendarRefreshTrigger((t) => t + 1);
  };

  const onFilterChange = (newFilters: FilterField[]) => {
    const newCriteria = { ...criteria };
    newCriteria.filterFields = newFilters;
    setCriteria(newCriteria);
    saveFilterFields(FILTERS_STORAGE_KEY, newFilters, QUERY_SEARCH_FIELDS);
  };
  useEffect(() => {
    if (workOrderId && isNumeric(workOrderId)) {
      setOpenDrawerForSingleWO(true);
      dispatch(getSingleWorkOrder(Number(workOrderId)));
    }
  }, [workOrderId]);

  //see changes in ui on edit
  useEffect(() => {
    if (singleWorkOrder || (workOrders?.content?.length ?? 0)) {
      const currentInContent = workOrders?.content?.find(
        (workOrder) => workOrder?.id === currentWorkOrder?.id
      );
      const updatedWorkOrder = openDrawerForSingleWO
        ? singleWorkOrder ?? currentInContent
        : currentInContent;
      if (updatedWorkOrder) {
        if (openDrawerFromUrl) {
          setCurrentWorkOrder(updatedWorkOrder);
        } else {
          handleOpenDrawer(updatedWorkOrder);
          setOpenDrawerFromUrl(true);
        }
      }
    }
  }, [singleWorkOrder, workOrders.content]);

  useEffect(() => {
    if (locationParam || assetParam) {
      if (locationParam && isNumeric(locationParam)) {
        dispatch(getSingleLocation(Number(locationParam)));
      }
      if (assetParam && isNumeric(assetParam)) {
        dispatch(getSingleAsset(Number(assetParam)));
      }
    }
    if (viewParam === 'calendar') {
      setCurrentTab('calendar');
    }
  }, []);

  useEffect(() => {
    const newParam = searchParams.get('new');

    if (newParam === 'true') {
      setOpenAddModal(true);

      const newParams = new URLSearchParams(searchParams);
      newParams.delete('new');

      setSearchParams(newParams);
    }
  }, [searchParams]);

  useEffect(() => {
    let shouldOpen1 = locationParam && locationParamObject;
    let shouldOpen2 = assetParam && assetParamObject;
    if (shouldOpen1 || shouldOpen2) {
      setOpenAddModal(true);
    }
  }, [locationParamObject, assetParamObject]);

  const formatValues = (values) => {
    const newValues = { ...values };
    newValues.primaryUser = formatSelect(newValues.primaryUser);
    newValues.location = formatSelect(newValues.location);
    newValues.team = formatSelect(newValues.team);
    newValues.asset = formatSelect(newValues.asset);
    newValues.assignedTo = formatSelectMultiple(newValues.assignedTo);
    newValues.customers = formatSelectMultiple(newValues.customers);
    newValues.priority = newValues.priority ? newValues.priority.value : 'NONE';
    // Pilar Pekerjaan (6 Pilar CMMS) — kirim kode kanonik.
    newValues.woType = newValues.woType
      ? newValues.woType.value || newValues.woType
      : 'CORRECTIVE';
    newValues.requiredSignature = Array.isArray(newValues.requiredSignature)
      ? newValues?.requiredSignature.includes('on')
      : newValues.requiredSignature;
    newValues.category = formatSelect(newValues.category);
    return formatCustomFields(newValues);
  };
  const onCreationSuccess = (newWorkOrder: WorkOrder) => {
    setOpenAddModal(false);
    // Work Order baru berstatus DRAFT (belum disetujui) sehingga tidak
    // tampil di daftar. Langsung buka detailnya agar bisa disetujui.
    handleOpenDetails(newWorkOrder.id);
    setCopyWorkOrderData(null);
    setCalendarRefreshTrigger((trigger) => trigger + 1);
    showSnackBar(t('wo_create_success'), 'success');
  };
  const onCreationFailure = (err) =>
    showSnackBar(getErrorMessage(err, t('wo_create_failure')), 'error');
  const onEditSuccess = () => {
    setOpenUpdateModal(false);
    setCalendarRefreshTrigger((trigger) => trigger + 1);
    showSnackBar(t('changes_saved_success'), 'success');
  };
  const onEditFailure = (err) =>
    showSnackBar(getErrorMessage(err, t('wo_update_failure')), 'error');
  const onDeleteSuccess = () => {
    showSnackBar(t('wo_delete_success'), 'success');
  };
  const onDeleteFailure = (err) =>
    showSnackBar(getErrorMessage(err, t('wo_delete_failure')), 'error');

  const criteriaRef = useRef(criteria);
  criteriaRef.current = criteria;
  const debouncedQueryChange = useMemo(
    () =>
      debounce((event) => {
        onSearchQueryChange<WorkOrder>(
          event,
          criteriaRef.current,
          setCriteria,
          [...QUERY_SEARCH_FIELDS.values()]
        );
      }, 1300),
    []
  );
  useEffect(() => {
    dispatch(getWorkOrders(criteria));
  }, [criteria]);

  useEffect(() => {
    if ((openAddModal || openUpdateModal) && !customFields.length) {
      dispatch(getCustomFields());
    }
  }, [openAddModal, openUpdateModal]);

  const columnHelper = createColumnHelper<WorkOrder>();

  const columns: CustomDatagridColumn2<WorkOrder>[] = [
    columnHelper.accessor('customId', {
      id: 'customId',
      header: () => t('id'),
      enableSorting: true,
      cell: (info) => (
        <Box sx={{ fontWeight: 700, fontFamily: 'monospace', fontSize: 13 }}>
          {info.getValue() || ''}
        </Box>
      ),
      size: 90
    }),
    columnHelper.accessor('status', {
      id: 'status',
      header: () => t('status'),
      enableSorting: true,
      cell: (info) => <StatusDot status={info.getValue()} />,
      size: 60
    }),
    columnHelper.accessor(
      (row) => row.woType || (row.title?.startsWith('[') ? row.title.split(']')[0].replace('[', '') : '') || row.category?.name || 'CORRECTIVE',
      {
        id: 'type',
        header: () => 'Jenis',
        enableSorting: true,
        cell: (info) => (
          <PillarBadge
            woType={info.row.original.woType}
            title={info.row.original.title}
            categoryName={info.row.original.category?.name}
          />
        ),
        size: 65
      }
    ),
    columnHelper.accessor('title', {
      id: 'title',
      header: () => t('title'),
      enableSorting: true,
      cell: (info) => {
        const raw = info.getValue() || '';
        // Bersihkan tag jenis atau progres jika ada di judul agar tabel rapi
        const clean = raw.replace(
          /^\[(CORRECTIVE|PREVENTIVE|MAINTENANCE|FABRIKASI|FABRICATION|INSPECTION|IMPROVISASI|PROGRES|PROGRESS)\]\s*/i,
          ''
        );
        return (
          <Typography
            variant="body2"
            sx={{
              fontWeight: 600,
              overflow: 'hidden',
              textOverflow: 'ellipsis',
              whiteSpace: 'nowrap',
              maxWidth: 320
            }}
            title={raw}
          >
            {clean || raw}
          </Typography>
        );
      },
      size: 260
    }),
    columnHelper.accessor('priority', {
      id: 'priority',
      header: () => 'Urgensi',
      enableSorting: true,
      cell: (info) => <SignalPriority priority={info.getValue()} />,
      size: 75
    }),
    columnHelper.accessor(
      (row) => {
        const users = [];
        if (row.primaryUser) users.push(row.primaryUser);
        if (row.assignedTo) users.push(...row.assignedTo);
        return Array.from(new Map(users.map((u) => [u.id, u])).values());
      },
      {
        id: 'assignedTo',
        header: () => t('assigned_to'),
        enableSorting: true,
        cell: (info) => <UserAvatars users={info.getValue()} />,
        size: 130
      }
    ),
    columnHelper.accessor('dueDate', {
      id: 'dueDate',
      header: () => t('due_date'),
      enableSorting: true,
      cell: (info) => {
        const d = info.getValue();
        return d ? getFormattedDate(d, true) : '-';
      },
      size: 120
    }),
    columnHelper.accessor((row) => row.asset?.name, {
      id: 'asset',
      header: () => t('asset_name'),
      enableSorting: true,
      cell: (info) => info.getValue() || '-',
      size: 140
    })
  ];

  const defaultFields: Array<IField> = [
    {
      name: 'title',
      type: 'text',
      label: t('title'),
      placeholder: t('wo.title_description'),
      required: true
    },
    {
      name: 'description',
      type: 'text',
      label: t('description'),
      placeholder: t('description'),
      multiple: true
    },
    {
      // Pilar Pekerjaan (6 Pilar CMMS): jenis pekerjaan, warna signature,
      // dan tata kelola. Ditampilkan sebagai kartu agar jelas.
      name: 'woType',
      type: 'pillar',
      label: t('work_pillar'),
      required: true
    },
    {
      name: 'image',
      type: 'file',
      fileType: 'image',
      label: t('image')
    },
    {
      name: 'location',
      type: 'select',
      type2: 'location',
      label: t('location'),
      placeholder: t('select_location')
    },
    {
      name: 'asset',
      type: 'select',
      type2: 'asset',
      label: t('asset'),
      placeholder: t('select_asset'),
      relatedFields: [{ field: 'location' }]
    },
    {
      name: 'dueDate',
      type: 'date',
      label: t('due_date')
    },
    {
      name: 'estimatedStartDate',
      type: 'date',
      label: t('estimated_start_date')
    },
    {
      name: 'estimatedDuration',
      type: 'number',
      label: t('estimated_duration'),
      placeholder: t('hours')
    },
    {
      name: 'priority',
      type: 'select',
      label: t('priority'),
      type2: 'priority'
    },
    {
      name: 'category',
      type: 'select',
      label: t('category'),
      type2: 'category',
      category: 'work-order-categories'
    },
    {
      name: 'primaryUser',
      type: 'select',
      label: t('primary_worker'),
      type2: 'user'
    },
    {
      name: 'assignedTo',
      type: 'select',
      label: t('additional_workers'),
      type2: 'user',
      multiple: true
    },
    {
      name: 'customers',
      type: 'select',
      label: t('customers'),
      type2: 'customer',
      multiple: true
    },
    {
      name: 'team',
      type: 'select',
      type2: 'team',
      label: t('team'),
      placeholder: t('select_team')
    },
    {
      name: 'tasks',
      type: 'select',
      type2: 'task',
      label: t('tasks'),
      placeholder: t('select_tasks')
    },
    {
      name: 'files',
      type: 'file',
      multiple: true,
      label: t('files'),
      fileType: 'file'
    },
    {
      name: 'requiredSignature',
      type: 'switch',
      label: t('requires_signature')
    },
    ...getCustomFieldsIFields(customFields, CustomFieldEntityType.WORK_ORDER)
  ];
  const defaultShape: { [key: string]: any } = {
    title: Yup.string().required(t('required_wo_title')),
    // Pilar Pekerjaan wajib dipilih (menentukan jenis & warna signature).
    woType: Yup.string().required(t('required_work_pillar')),
    ...getCustomFieldsRequiredShape(
      customFields,
      CustomFieldEntityType.WORK_ORDER,
      t
    )
  };
  const getFieldsAndShapes = (): [Array<IField>, { [key: string]: any }] => {
    return getWOFieldsAndShapes(defaultFields, defaultShape);
  };
  const renderWorkOrderAddModal = () => (
    <Dialog
      fullWidth
      maxWidth="md"
      open={openAddModal}
      onClose={() => {
        if (isFormDirty) {
          setOpenDiscardDialog(true);
        } else {
          setOpenAddModal(false);
          setCopyWorkOrderData(null);
        }
      }}
    >
      <DialogTitle
        sx={{
          p: 3
        }}
      >
        <Typography variant="h4" gutterBottom>
          {copyWorkOrderData ? t('copy_wo') : t('add_wo')}
        </Typography>
        <Typography variant="subtitle2">{t('add_wo_description')}</Typography>
      </DialogTitle>
      <DialogContent
        dividers
        sx={{
          p: 3
        }}
      >
        <Box>
          <Form
            fields={getFieldsAndShapes()[0]}
            validation={Yup.object().shape(getFieldsAndShapes()[1])}
            submitText={t('add')}
            values={
              copyWorkOrderData
                ? {
                    ...copyWorkOrderData,
                    tasks: tasks.map((task) => ({
                      ...task,
                      id: randomInt(),
                      taskBase: { ...task.taskBase, id: null }
                    })),
                    ...getWOBaseValues(t, copyWorkOrderData),
                    id: null
                  }
                : {
                    requiredSignature: false,
                    dueDate: initialDueDate,
                    asset: assetParamObject
                      ? {
                          label: assetParamObject.name,
                          value: assetParamObject.id
                        }
                      : null,
                    location: locationParamObject
                      ? {
                          label: locationParamObject.name,
                          value: locationParamObject.id
                        }
                      : null,
                    estimatedDuration: 1,
                    // Default Pilar Pekerjaan: Corrective (paling umum).
                    woType: {
                      label: 'Corrective Maintenance (CM)',
                      value: 'CORRECTIVE'
                    }
                  }
            }
            onChange={() => setIsFormDirty(true)}
            onSubmit={async (values) => {
              setIsFormDirty(false);
              if (workOrders.totalElements === 0)
                fireGa4Event('first_wo_creation');
              let formattedValues = formatValues(values);
              try {
                const uploadedFiles = await uploadFiles(
                  formattedValues.files,
                  formattedValues.image
                );

                const imageAndFiles = getImageAndFiles(uploadedFiles);
                formattedValues = {
                  ...formattedValues,
                  image: imageAndFiles.image,
                  files: imageAndFiles.files
                };

                const newWo: WorkOrder = await dispatch(
                  addWorkOrder(formattedValues)
                );
                onCreationSuccess(newWo);
              } catch (err) {
                onCreationFailure(err);
                throw err;
              }
            }}
          />
        </Box>
      </DialogContent>
      <ConfirmDialog
        open={openDiscardDialog}
        onCancel={() => setOpenDiscardDialog(false)}
        onConfirm={() => {
          setOpenDiscardDialog(false);
          setOpenAddModal(false);
          setCopyWorkOrderData(null);
          setIsFormDirty(false);
        }}
        confirmText={t('discard_changes')}
        question={t('discard_changes_question')}
      />
    </Dialog>
  );
  const renderWorkOrderUpdateModal = () => (
    <Dialog
      fullWidth
      maxWidth="md"
      open={openUpdateModal}
      onClose={() => setOpenUpdateModal(false)}
    >
      <DialogTitle
        sx={{
          p: 3
        }}
      >
        <Typography variant="h4" gutterBottom>
          {t('Edit Work Order')}
        </Typography>
        <Typography variant="subtitle2">
          {t('Fill in the fields below to update the Work Order')}
        </Typography>
      </DialogTitle>
      <DialogContent
        dividers
        sx={{
          p: 3
        }}
      >
        <Box>
          <Form
            fields={getFieldsAndShapes()[0]}
            validation={Yup.object().shape(getFieldsAndShapes()[1])}
            submitText={t('save')}
            values={{
              ...(currentWorkOrder ?? singleWorkOrder),
              tasks,
              ...getWOBaseValues(t, currentWorkOrder ?? singleWorkOrder)
            }}
            onChange={({ field, e }) => {}}
            onSubmit={async (values) => {
              let formattedValues = formatValues(values);
              const targetWO = currentWorkOrder ?? singleWorkOrder;

              try {
                const imageAndFiles = await handleFileUpload(
                  {
                    files: formattedValues.files,
                    image: formattedValues.image
                  },
                  uploadFiles
                );

                formattedValues = {
                  ...formattedValues,
                  image: imageAndFiles.image,
                  files: imageAndFiles.files
                };

                await dispatch(
                  //TODO editTask
                  patchTasksOfWorkOrder(
                    targetWO?.id,
                    formattedValues.tasks.map((task) => {
                      return {
                        ...task.taskBase,
                        options: task.taskBase.options.map(
                          (option) => option.label
                        )
                      };
                    })
                  )
                );

                const updated = await dispatch(
                  editWorkOrder(targetWO?.id, formattedValues)
                );
                if (updated) {
                  setCurrentWorkOrder(updated);
                }

                await onEditSuccess();
              } catch (err) {
                onEditFailure(err);
                throw err; // Re-throw to maintain the rejection behavior
              }
            }}
          />
        </Box>
      </DialogContent>
    </Dialog>
  );
  const exportMenuItems: { key: ExportEntityType; label: string }[] = [
    { key: 'work-orders', label: 'export_work_orders' },
    { key: 'costs-times', label: 'export_cost_and_time' }
  ];
  const renderMenu = () => (
    <Menu
      id="basic-menu"
      anchorEl={anchorEl}
      open={openMenu}
      onClose={handleCloseMenu}
      MenuListProps={{
        'aria-labelledby': 'basic-button'
      }}
    >
      {hasViewOtherPermission(PermissionEntity.WORK_ORDERS) &&
        exportMenuItems.map((item) => (
          <MenuItem
            key={item.key}
            disabled={loadingExport[item.key]}
            onClick={async () => {
              try {
                await exportEntity(item.key);
              } catch (error) {
                showSnackBar(t('Export failed'), 'error');
              }
              handleCloseMenu();
            }}
          >
            <Stack spacing={2} direction="row">
              {loadingExport[item.key] && <CircularProgress size="1rem" />}
              <Typography>{t(item.label)}</Typography>
            </Stack>
          </MenuItem>
        ))}
    </Menu>
  );
  return (
    <>
      <Helmet>
        <title>{t('work_orders')}</title>
      </Helmet>
      <Box justifyContent="center" alignItems="stretch" paddingX={4}>
        <FolderTabsContainer sx={{ my: 1 }}>
          <FolderTabs
            onChange={handleTabsChange}
            value={currentTab}
            variant="scrollable"
            scrollButtons="auto"
          >
            {tabs
              .filter((tab) => !tab.hidden)
              .map((tab) =>
                tab.disabled ? (
                  <Tooltip
                    title={
                      tab.requiresUpgrade ? t('upgrade_now') : t('Coming Soon')
                    }
                    placement="top"
                    key={tab.value}
                  >
                    <span>
                      <FolderTab
                        label={tab.label}
                        value={tab.value}
                        disabled={tab.disabled}
                      />
                    </span>
                  </Tooltip>
                ) : (
                  <FolderTab key={tab.value} label={tab.label} value={tab.value} />
                )
              )}
          </FolderTabs>
          <Stack direction={'row'} alignItems="center" spacing={1} sx={{ mb: 0.5 }}>
            <IconButton onClick={handleOpenMenu} color="primary">
              <MoreVertTwoToneIcon />
            </IconButton>
            {hasCreatePermission(PermissionEntity.WORK_ORDERS) && (
              <SplitButton
                onMainClick={() => setOpenAddModal(true)}
                startIcon={<AddTwoToneIcon />}
                sx={{ mx: 2, my: 0.5 }}
                label={t('work_order')}
                menuItems={
                  hasViewPermission(PermissionEntity.SETTINGS) &&
                  hasFeature(PlanFeature.IMPORT_CSV)
                    ? [
                        {
                          label: t('import_from_spreadsheet'),
                          onClick: () => navigate('/app/imports/work-orders')
                        }
                      ]
                    : []
                }
              />
            )}
          </Stack>
        </FolderTabsContainer>
        <FolderTabCard
          sx={{
            py: 2,
            display: 'flex',
            flexDirection: 'column',
            alignItems: 'center'
          }}
        >
          {/* Di view kalender filter sudah menyatu di toolbar kalender
              (1 baris), jadi filter bar terpisah disembunyikan. */}
          {currentTab === 'list' && (
            <WOFilterBar
              values={filterValues}
              onChange={handleWOFilterChange}
              onReset={handleResetFilters}
              totalElements={workOrders.totalElements}
            />
          )}
          {currentTab === 'list' && <Divider sx={{ mt: 1 }} />}
          <Box sx={{ width: '100%' }}>
            {currentTab === 'list' ? (
              <CustomDatagrid2
                columns={columns}
                data={workOrders.content}
                loading={loadingGet}
                pagination={pagination}
                onPaginationChange={setPagination}
                totalRows={workOrders.totalElements}
                pageSizeOptions={[10, 20, 50]}
                sorting={sorting}
                onSortingChange={setSorting}
                columnOrder={columnOrder}
                onColumnOrderChange={setColumnOrder}
                columnSizing={columnSizing}
                onColumnSizingChange={setColumnSizing}
                columnVisibility={columnVisibility}
                onColumnVisibilityChange={setColumnVisibility}
                onRowClick={(row) => handleOpenDetails(row.id)}
                noRowsMessage={t('noRows.wo.message')}
                noRowsAction={t('noRows.wo.action')}
                enableColumnReordering
                enableColumnResizing
                pinnedColumns={pinnedColumns}
                onPinnedColumnsChange={setPinnedColumns}
              />
            ) : (
              <WorkOrderCalendar
                handleAddWorkOrder={(date: Date) => {
                  setInitialDueDate(date);
                  setOpenAddModal(true);
                }}
                handleOpenDetails={(id, type) => {
                  if (type === 'WORK_ORDER') handleOpenDetails(id);
                  else navigate(getPreventiveMaintenanceUrl(id));
                }}
                companyId={
                  criteria?.filterFields?.find((ff) => ff.field === 'company')
                    ?.values?.[0] ?? null
                }
                filterFields={criteria.filterFields}
                eventsRefreshTrigger={calendarRefreshTrigger}
                filterValues={filterValues}
                onFilterChange={handleWOFilterChange}
                onFilterReset={handleResetFilters}
                totalElements={workOrders.totalElements}
              />
            )}
          </Box>
        </FolderTabCard>
      </Box>
      {renderWorkOrderAddModal()}
      {renderWorkOrderUpdateModal()}
      <Drawer
        anchor="right"
        open={openDrawer}
        onClose={handleCloseDetails}
        PaperProps={{
          sx: {
            width: { xs: '100%', sm: '85%', md: '640px', lg: '700px' },
            boxShadow: '-12px 0 40px rgba(0,0,0,0.18)',
            borderTopLeftRadius: { xs: 0, sm: 20 },
            borderBottomLeftRadius: { xs: 0, sm: 20 },
            bgcolor: 'background.paper',
            overflowX: 'hidden'
          }
        }}
      >
        {(currentWorkOrder ?? singleWorkOrder) ? (
          <WorkOrderDetails
            workOrder={currentWorkOrder ?? singleWorkOrder}
            onEdit={handleOpenUpdate}
            tasks={tasks}
            onDelete={handleOpenDelete}
            onCopy={handleCopyWorkOrder}
            onClose={handleCloseDetails}
          />
        ) : null}
      </Drawer>
      <ConfirmDialog
        open={openDelete}
        onCancel={() => {
          setOpenDelete(false);
          setOpenDrawer(true);
        }}
        onConfirm={() => handleDelete((currentWorkOrder ?? singleWorkOrder)?.id)}
        confirmText={t('to_delete')}
        question={t('confirm_delete_wo')}
      />
      {renderMenu()}
    </>
  );
}

export default WorkOrders;
