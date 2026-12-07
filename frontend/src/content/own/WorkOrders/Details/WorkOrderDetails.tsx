import {
  Alert,
  Box,
  Button,
  Card,
  CircularProgress,
  debounce,
  Divider,
  Grid,
  IconButton,
  Link,
  List,
  ListItem,
  ListItemText,
  ListSubheader,
  Menu,
  MenuItem,
  Select,
  Stack,
  Step,
  StepLabel,
  Stepper,
  styled,
  Tab,
  Tabs,
  TextField,
  Typography,
  Chip,
  alpha,
  useTheme
} from '@mui/material';
import {
  FolderTab,
  FolderTabs,
  FolderTabsContainer
} from 'src/components/FolderTabs';
import { SignalPriority, PillarBadge } from '../WOVisuals';
import { pillarName } from '../../../../utils/pillars';
import WorkOrder from '../../../../models/owns/workOrder';
import {
  ChangeEvent,
  Fragment,
  useContext,
  useEffect,
  useMemo,
  useState
} from 'react';
import { useTranslation } from 'react-i18next';
import { useNavigate, useSearchParams } from 'react-router-dom';
import EditTwoToneIcon from '@mui/icons-material/EditTwoTone';
import DeleteTwoToneIcon from '@mui/icons-material/DeleteTwoTone';
import ReportConfigModal from './ReportConfigModal';
import SendReportModal from './SendReportModal';
import Tasks from './Tasks';
import TimeSection from './TimeSection';
import CostSection from './CostSection';
import LinkTwoToneIcon from '@mui/icons-material/LinkTwoTone';
import ArchiveTwoToneIcon from '@mui/icons-material/ArchiveTwoTone';
import PictureAsPdfTwoToneIcon from '@mui/icons-material/PictureAsPdfTwoTone';
import PriorityWrapper from '../../components/display/PriorityWrapper';
import TimerTwoToneIcon from '@mui/icons-material/TimerTwoTone';
import {
  changeWorkOrderStatus,
  editWorkOrder,
  removeFileFromWorkOrder
} from '../../../../slices/workOrder';
import { useDispatch, useSelector } from '../../../../store';
import MoreVertTwoToneIcon from '@mui/icons-material/MoreVertTwoTone';
import SelectParts from '../../components/form/SelectParts';
import ImageViewer from 'react-simple-image-viewer';
import {
  editPartQuantity,
  editWOPartQuantities,
  getPartQuantitiesByWorkOrder
} from '../../../../slices/partQuantity';
import Labor from '../../../../models/owns/labor';
import { controlTimer, editLabor, getLabors } from '../../../../slices/labor';
import {
  durationToHours,
  getHoursAndMinutesAndSeconds
} from '../../../../utils/formatters';
import { getAdditionalCosts } from '../../../../slices/additionalCost';
import { getTasksByWorkOrder } from '../../../../slices/task';
import { Task } from '../../../../models/owns/tasks';
import LinkModal from './LinkModal';
import { CustomSnackBarContext } from '../../../../contexts/CustomSnackBarContext';
import { deleteRelation, getRelations } from '../../../../slices/relation';
import Relation, { relationTypes } from '../../../../models/owns/relation';
import { CompanySettingsContext } from '../../../../contexts/CompanySettingsContext';
import {
  getAssetUrl,
  getPreventiveMaintenanceUrl,
  getPublicRequestUrl,
  getUserUrl,
  getWorkOrderUrl
} from '../../../../utils/urlPaths';
import CompleteWOModal from './CompleteWOModal';
import useAuth from '../../../../hooks/useAuth';
import { PermissionEntity } from '../../../../models/owns/role';
import { getSingleUserMini } from '../../../../slices/user';
import FilesList from '../../components/display/FilesList';
import { PlanFeature } from '../../../../models/owns/subscriptionPlan';
import PartQuantitiesList from '../../components/display/PartQuantitiesList';
import WorkOrderPartUsage from './WorkOrderPartUsage';
import AddFileModal from './AddFileModal';
import CommentsSection from './CommentsSection';
import { useLicenseEntitlement } from '../../../../hooks/useLicenseEntitlement';
import { getCustomFieldValuesForDetails } from '../../type';
import { getErrorMessage } from '../../../../utils/api';
import { getCommentsCountByWorkOrder } from '../../../../slices/comment';
import { getWorkOrderHistories } from '../../../../slices/workOrderHistory';
import ContentCopyIcon from '@mui/icons-material/ContentCopy';
import CloseIcon from '@mui/icons-material/Close';
import CheckTwoToneIcon from '@mui/icons-material/CheckTwoTone';
import EmailTwoToneIcon from '@mui/icons-material/EmailTwoTone';
import { ContentCopyTwoTone } from '@mui/icons-material';
import { absoluteFileUrl } from '../../../../utils/fileUrl';

const LabelWrapper = styled(Box)(
  ({ theme }) => `
    font-size: ${theme.typography.pxToRem(10)};
    font-weight: bold;
    text-transform: uppercase;
    border-radius: ${theme.general.borderRadiusSm};
    padding: ${theme.spacing(0.9, 1.5, 0.7)};
    line-height: 1;
  `
);

interface WorkOrderDetailsProps {
  workOrder: WorkOrder;
  onEdit: (id: number) => void;
  onDelete: (id: number) => void;
  onCopy: (workOrder: WorkOrder) => void;
  tasks: Task[];
  onClose: () => void;
}

export default function WorkOrderDetails(props: WorkOrderDetailsProps) {
  const { workOrder, onEdit, tasks, onDelete, onCopy, onClose } = props;
  const theme = useTheme();
  const { showSnackBar } = useContext(CustomSnackBarContext);  const { getFormattedDate, getUserNameById, getFormattedCurrency } =
    useContext(CompanySettingsContext);
  const { t }: { t: any } = useTranslation();
  const { user, hasEditPermission, hasDeletePermission, hasCreatePermission } =
    useAuth();
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();
  const commentIdParam = searchParams.get('commentId');
  const [openAddFileModal, setOpenAddFileModal] = useState<boolean>(false);
  const [openLinkModal, setOpenLinkModal] = useState<boolean>(false);
  const [openCompleteModal, setOpenCompleteModal] = useState<boolean>(false);
  const [openReportConfigModal, setOpenReportConfigModal] =
    useState<boolean>(false);
  const [openSendReportModal, setOpenSendReportModal] =
    useState<boolean>(false);
  const [currentTab, setCurrentTab] = useState<string>('details');
  const [changingStatus, setChangingStatus] = useState<boolean>(false);
  const { partQuantitiesByWorkOrder, loadingPartQuantities } = useSelector(
    (state) => state.partQuantities
  );
  const partQuantities = partQuantitiesByWorkOrder[workOrder.id] ?? [];
  const { tasksByWorkOrder } = useSelector((state) => state.tasks);
  const currentTasks = tasks?.length
    ? tasks
    : tasksByWorkOrder[workOrder.id] ?? [];
  const [controllingTime, setControllingTime] = useState<boolean>(false);
  const { timesByWorkOrder, loadingLabors } = useSelector(
    (state) => state.labors
  );
  const { workOrderHistories } = useSelector(
    (state) => state.workOrderHistories
  );
  const { relationsByWorkOrder, loadingRelations } = useSelector(
    (state) => state.relations
  );
  const currentWorkOrderHistories = workOrderHistories[workOrder.id] ?? [];
  const currentWorkOrderRelations = relationsByWorkOrder[workOrder.id] ?? [];
  const labors = timesByWorkOrder[workOrder.id] ?? [];
  const primaryTime = labors.find(
    (labor) => labor?.logged && labor?.assignedTo?.id === user?.id
  );
  const runningTimer = primaryTime?.status === 'RUNNING';
  const { costsByWorkOrder, loadingCosts } = useSelector(
    (state) => state.additionalCosts
  );
  const additionalCosts = costsByWorkOrder[workOrder.id] ?? [];
  const { commentsCountByWorkOrder } = useSelector((state) => state.comments);
  const commentsCount = commentsCountByWorkOrder[workOrder.id]?.count ?? 0;
  const dispatch = useDispatch();
  const [anchorEl, setAnchorEl] = useState<null | HTMLElement>(null);
  const openMenu = Boolean(anchorEl);
  const { companySettings, hasFeature } = useAuth();
  const { workOrderConfiguration, generalPreferences } = companySettings;
  const [generatingReport, setGeneratingReport] = useState<boolean>(false);
  const [openEditPrimaryTime, setOpenEditPrimaryTime] =
    useState<boolean>(false);
  const [primaryTimeHours, setPrimaryTimeHours] = useState<number>();
  const [primaryTimeMinutes, setPrimaryTimeMinutes] = useState<number>();
  const [savingPrimaryTime, setSavingPrimaryTime] = useState<boolean>(false);
  const [commentId, setCommentId] = useState<number>(null);

  useEffect(() => {
    dispatch(getCommentsCountByWorkOrder(workOrder.id));
  }, [workOrder.id, dispatch]);

  useEffect(() => {
    if (commentIdParam) {
      setCurrentTab('comments');
      setCommentId(Number(commentIdParam));
      const newParams = new URLSearchParams(searchParams);
      newParams.delete('commentId');

      setSearchParams(newParams);
    }
  }, [commentIdParam]);

  useEffect(() => {
    const minis = usersMini ?? [];
    [workOrder.createdBy, workOrder.parentRequest?.createdBy].forEach(
      (createdBy) => {
        if (!minis.find((user) => user?.id === createdBy) && createdBy) {
          dispatch(getSingleUserMini(createdBy));
        }
      }
    );
  }, []);

  const { usersMini } = useSelector((state) => state.users);
  // Preload mini user info for createdBy / completedBy (which arrive as IDs)
  useEffect(() => {
    const ids = [workOrder.createdBy, workOrder.completedBy].filter(
      (id): id is number => id != null && !usersMini.some((u) => u.id === id)
    );
    ids.forEach((id) => dispatch(getSingleUserMini(id)));
  }, [workOrder.createdBy, workOrder.completedBy, usersMini.length]);
  const resolveUser = (id?: number | null) =>
    id ? usersMini.find((u) => u?.id === id) : undefined;
  const resolveUserName = (id?: number | null) => {
    const user = resolveUser(id);
    if (user) return `${user.firstName} ${user.lastName}`;
    if (!id) return null;
    // belum ada di mini → akan di-fetch oleh useEffect di atas
    return `${id}`;
  };
  const [isImageViewerOpen, setIsImageViewerOpen] = useState<boolean>(false);
  const [currentImage, setCurrentImage] = useState<string>();
  const [currentImages, setCurrentImages] = useState<string[]>();

  const handleOpenMenu = (event: React.MouseEvent<HTMLButtonElement>) => {
    setAnchorEl(event.currentTarget);
  };
  const handleCloseMenu = () => {
    setAnchorEl(null);
  };
  const onArchiveSuccess = () => {
    onClose();
    showSnackBar(t('wo_archive_success'), 'success');
  };
  const onArchiveFailure = (err) =>
    showSnackBar(t('wo_archive_failure'), 'error');
  const onArchive = () => {
    handleCloseMenu();
    if (window.confirm(t('wo_archive_confirm') + workOrder.title + ' ?')) {
      dispatch(editWorkOrder(workOrder?.id, { ...workOrder, archived: true }))
        .then(onArchiveSuccess)
        .catch(onArchiveFailure);
    }
  };
  const onGenerateReport = () => {
    handleCloseMenu();
    setOpenReportConfigModal(true);
  };
  const onEmailContractors = () => {
    handleCloseMenu();
    setOpenSendReportModal(true);
  };
  useEffect(() => {
    dispatch(getPartQuantitiesByWorkOrder(workOrder.id));
    dispatch(getLabors(workOrder.id));
    dispatch(getAdditionalCosts(workOrder.id));
    dispatch(getTasksByWorkOrder(workOrder.id));
    dispatch(getRelations(workOrder.id));
    dispatch(getWorkOrderHistories(workOrder.id));
  }, [workOrder.id]);
  useEffect(() => {
    const [hours, minutes] = getHoursAndMinutesAndSeconds(
      primaryTime?.duration
    );
    setPrimaryTimeHours(hours);
    setPrimaryTimeMinutes(minutes);
  }, [primaryTime]);

  const setImageState = (images: string[], image: string) => {
    setCurrentImage(image);
    setCurrentImages(images);
    setIsImageViewerOpen(true);
  };
  const canComplete = (): boolean => {
    let error;
    const fieldsToTest = [
      {
        name: 'completeFiles',
        condition:
          (workOrder.files?.length ?? 0) +
            commentsCountByWorkOrder[workOrder.id]?.withFilesCount ===
          0,
        message: 'required_files_on_completion'
      },
      {
        name: 'completeTasks',
        condition: tasks.some((task) => !task.value),
        message: 'required_tasks_on_completion'
      },
      {
        name: 'completeTime',
        condition: labors.filter((labor) => labor.duration).length === 0,
        message: 'required_labor_on_completion'
      },
      {
        name: 'completeParts',
        condition: !partQuantities.length,
        message: 'required_part_on_completion'
      },
      {
        name: 'completeCost',
        condition: !additionalCosts.length,
        message: 'required_cost_on_completion'
      }
    ];
    fieldsToTest.every((field) => {
      const fieldConfig = workOrderConfiguration?.workOrderFieldConfigurations?.find(
        (woFC) => woFC?.fieldName === field.name
      );
      if (fieldConfig?.fieldType === 'REQUIRED' && field.condition) {
        showSnackBar(t(field.message), 'error');
        error = true;
        return false;
      }
      return true;
    });

    return !error;
  };
  const isParent = (relation: Relation): boolean => {
    return relation?.parent?.id === workOrder?.id;
  };
  const onPartQuantityChange = (value: string, partQuantity) => {
    dispatch(
      editPartQuantity(workOrder.id, partQuantity.id, Number(value), false)
    )
      .then(() => showSnackBar(t('quantity_change_success'), 'success'))
      .catch((err) => showSnackBar(t('quantity_change_failure'), 'error'));
  };
  const debouncedPartQuantityChange = useMemo(
    () => debounce(onPartQuantityChange, 1500),
    []
  );
  const onCompleteWO = (
    signature: string | undefined,
    feedback: string | undefined
  ) => {
    setChangingStatus(true);
    return dispatch(
      changeWorkOrderStatus(workOrder?.id, {
        status: 'COMPLETE',
        feedback: feedback ?? null,
        signature
      })
    )
      .then(() => dispatch(getLabors(workOrder?.id)))
      .finally(() => setChangingStatus(false));
  };
  const groupRelations = (
    relations: Relation[]
  ): { [key: string]: { id: number; workOrder: WorkOrder }[] } => {
    const result = {};
    relationTypes.forEach((relationType) => {
      result[relationType] = [];
    });
    relations.forEach((relation) => {
      if (!relation) return;
      const parent = relation.parent ?? null;
      const child = relation.child ?? null;
      const pushIfValid = (key: string, wo: WorkOrder) => {
        if (wo) result[key].push({ id: relation.id, workOrder: wo });
      };
      switch (relation.relationType) {
        case 'BLOCKS':
          if (isParent(relation)) {
            pushIfValid('BLOCKS', child);
          } else pushIfValid('BLOCKED_BY', parent);
          break;
        case 'DUPLICATE_OF':
          if (isParent(relation)) {
            pushIfValid('DUPLICATE_OF', child);
          } else pushIfValid('DUPLICATED_BY', parent);
          break;
        case 'RELATED_TO':
          pushIfValid(
            'RELATED_TO',
            isParent(relation) ? child : parent
          );
          break;
        case 'SPLIT_FROM':
          if (isParent(relation)) {
            pushIfValid('SPLIT_FROM', child);
          } else pushIfValid('SPLIT_TO', parent);
          break;
        default:
          break;
      }
    });

    return result;
  };
  // Alur proses Work Order (ringkasan tahapan, setara stepper di Request).
  const processStages = [
    'DRAFT',
    'APPROVED',
    'PLANNED',
    'SCHEDULED',
    'IN_PROGRESS',
    'COMPLETE',
    'CLOSED'
  ];
  const stageIndex = (() => {
    const s = (workOrder?.status || '').toUpperCase();
    const i = processStages.indexOf(s);
    if (i >= 0) return i;
    // Status di luar alur (ON_HOLD, REJECTED, ...) → tentukan posisi terdekat.
    if (s === 'OPEN') return 0;
    if (s === 'VERIFIED') return processStages.indexOf('CLOSED');
    if (s === 'REJECTED' || s === 'CANCELLED') return -1;
    return 0;
  })();
  const isTerminated = ['REJECTED', 'CANCELLED'].includes(
    (workOrder?.status || '').toUpperCase()
  );

  const workOrderStatuses = [
    'DRAFT',
    'APPROVED',
    'PLANNED',
    'SCHEDULED',
    'OPEN',
    'IN_PROGRESS',
    'ON_HOLD',
    'COMPLETE',
    'VERIFIED',
    'CLOSED',
    'REJECTED',
    'CANCELLED'
  ];
  const tabs = [
    { value: 'details', label: t('details') },
    {
      value: 'comments',
      label: `${t('comments')}${commentsCount > 0 ? ` (${commentsCount})` : ''}`
    },
    {
      value: 'history',
      label: `${t('history')}${currentWorkOrderHistories.length > 0 ? ` (${currentWorkOrderHistories.length})` : ''}`
    }
  ];

  const getPath = (resource: string, id: number) => {
    switch (resource) {
      case 'asset':
        return getAssetUrl(id);
      case 'team':
        return `/app/people-teams/teams/${id}`;
      default:
        return `/app/${resource}s/${id}`;
    }
  };
  const onSavePrimaryTime = () => {
    setSavingPrimaryTime(true);
    const duration = primaryTimeHours * 3600 + primaryTimeMinutes * 60;
    dispatch(
      editLabor(primaryTime.id, workOrder.id, {
        ...primaryTime,
        duration
      })
    )
      .then(() => {
        setOpenEditPrimaryTime(false);
      })
      .finally(() => setSavingPrimaryTime(false));
  };
  const cleanWOTitle = (title?: string) => {
    if (!title) return '';
    return title.replace(
      /^(CORRECTIVE|PREVENTIVE|EMERGENCY|IMPROVISASI|FABRIKASI|MODIFIKASI)\s*-\s*/i,
      ''
    );
  };

  const DetailTile = ({
    label,
    children
  }: {
    label: string | number;
    children: React.ReactNode;
  }) => (
    <Grid item xs={12} sm={6}>
      <Box
        sx={{
          p: 1.5,
          borderRadius: 1.5,
          border: '1px solid',
          borderColor: 'divider',
          backgroundColor: (theme) =>
            theme.palette.mode === 'dark'
              ? alpha(theme.palette.background.paper, 0.4)
              : alpha(theme.palette.background.default, 0.7),
          height: '100%',
          display: 'flex',
          flexDirection: 'column',
          justifyContent: 'center',
          transition: 'all 0.15s ease',
          '&:hover': {
            borderColor: 'primary.main',
            boxShadow: '0 2px 6px rgba(0,0,0,0.04)'
          }
        }}
      >
        <Typography
          variant="caption"
          sx={{
            color: 'text.secondary',
            fontWeight: 700,
            textTransform: 'uppercase',
            letterSpacing: '0.04em',
            fontSize: '0.675rem',
            mb: 0.5
          }}
        >
          {label}
        </Typography>
        {children}
      </Box>
    </Grid>
  );

  const BasicField = ({
    label,
    value,
    id,
    type,
    isLink
  }: {
    label: string | number;
    value?: string | number | null;
    type?: string;
    id?: number;
    isLink?: boolean;
  }) => {
    const hasValue = value !== null && value !== undefined && value !== '';
    return (
      <DetailTile label={label}>
        {hasValue ? (
          type && id ? (
            <Link
              href={getPath(type, id)}
              variant="body2"
              fontWeight={700}
              underline="hover"
              sx={{ wordBreak: 'break-word', color: 'primary.main' }}
            >
              {value}
            </Link>
          ) : isLink ? (
            <Link
              variant="body2"
              fontWeight={700}
              href={
                value.toString().startsWith('http')
                  ? value.toString()
                  : `https://${value}`
              }
              target="_blank"
              rel="noopener noreferrer"
              underline="hover"
              sx={{ wordBreak: 'break-word', color: 'primary.main' }}
            >
              {value}
            </Link>
          ) : (
            <Typography
              variant="body2"
              fontWeight={700}
              color="text.primary"
              sx={{ wordBreak: 'break-word' }}
            >
              {value}
            </Typography>
          )
        ) : (
          <Typography
            variant="body2"
            fontWeight={500}
            color="text.disabled"
          >
            -
          </Typography>
        )}
      </DetailTile>
    );
  };
  const handleTabsChange = (_event: ChangeEvent<{}>, value: string): void => {
    setCurrentTab(value);
  };
  const detailsFieldsToRender = (
    workOrder: WorkOrder
  ): {
    label: string;
    value: string | number;
    type?: 'location' | 'asset' | 'team';
    isLink?: boolean;
    id?: number;
  }[] => [
    {
      label: t('id'),
      value: workOrder.customId || `WO-${workOrder.id}`
    },
    {
      label: t('due_date'),
      value: getFormattedDate(workOrder.dueDate)
    },
    {
      label: t('estimated_start_date'),
      value: getFormattedDate(workOrder.estimatedStartDate)
    },
    {
      label: t('estimated_duration'),
      value: !!workOrder.estimatedDuration
        ? t('estimated_hours_in_text', { hours: workOrder.estimatedDuration })
        : null
    },
    {
      label: t('category'),
      value: workOrder.category?.name
    },
    {
      label: t('location'),
      value: workOrder.location?.name,
      type: 'location',
      id: workOrder.location?.id
    },
    {
      label: t('asset'),
      value: workOrder.asset?.name,
      type: 'asset',
      id: workOrder.asset?.id
    },
    {
      label: t('team'),
      value: workOrder.team?.name,
      type: 'team',
      id: workOrder.team?.id
    },
    {
      label: t('primary_worker'),
      value: workOrder.primaryUser
        ? `${workOrder.primaryUser.firstName} ${workOrder.primaryUser.lastName}`
        : null
    },
    {
      label: t('created_by'),
      value: resolveUserName(workOrder.createdBy)
    },
    {
      label: t('created_at'),
      value: getFormattedDate(workOrder.createdAt)
    },
    ...(workOrder.completedBy || workOrder.completedOn
      ? [
          {
            label: t('completed_by'),
            value: resolveUserName(workOrder.completedBy)
          },
          {
            label: t('completed_date'),
            value: getFormattedDate(workOrder.completedOn)
          }
        ]
      : []),
    ...(workOrder.requestId
      ? [
          {
            label: t('request_id'),
            value: `#${workOrder.requestId}`
          }
        ]
      : []),
    ...getCustomFieldValuesForDetails(
      workOrder.customFieldValues,
      getFormattedDate
    )
  ];
  return (
    <Grid
      container
      justifyContent="center"
      alignItems="stretch"
      spacing={2}
      padding={4}
    >
      <Grid
        item
        xs={12}
        display="flex"
        flexDirection="row"
        justifyContent="space-between"
        alignItems="center"
        sx={{
          pb: 1.5,
          borderBottom: '1px solid',
          borderColor: 'divider'
        }}
      >
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
          <Chip
            label={workOrder?.customId || `WO-${workOrder?.id}`}
            size="small"
            color="primary"
            variant="outlined"
            sx={{ fontWeight: 800, fontFamily: 'monospace' }}
          />
          <PillarBadge
            woType={workOrder?.woType}
            title={workOrder?.title}
            categoryName={workOrder?.category?.name}
          />
          {/* Nama pilar agar jelas sifat pekerjaan ini (Corrective/PM/dll). */}
          <Typography variant="body2" sx={{ fontWeight: 700 }}>
            {pillarName(workOrder?.woType || workOrder?.title)}
          </Typography>
          <SignalPriority priority={workOrder?.priority} />
        </Box>
        <Box sx={{ display: 'flex', alignItems: 'center' }}>
          {hasEditPermission(PermissionEntity.WORK_ORDERS, workOrder) && (
            <IconButton
              onClick={() => onEdit(workOrder.id)}
              size="small"
              sx={{ mr: 0.5 }}
              title="Edit Work Order"
            >
              <EditTwoToneIcon color="primary" fontSize="small" />
            </IconButton>
          )}
          {hasEditPermission(PermissionEntity.WORK_ORDERS, workOrder) && (
            <IconButton
              onClick={handleOpenMenu}
              size="small"
              sx={{ mr: 0.5 }}
              title="Menu Lainnya"
            >
              <MoreVertTwoToneIcon fontSize="small" />
            </IconButton>
          )}
          {hasDeletePermission(PermissionEntity.WORK_ORDERS, workOrder) && (
            <IconButton
              onClick={() => onDelete(workOrder.id)}
              size="small"
              sx={{ mr: 0.5 }}
              title="Hapus Work Order"
            >
              <DeleteTwoToneIcon color="error" fontSize="small" />
            </IconButton>
          )}
          {onClose && (
            <IconButton
              onClick={onClose}
              size="small"
              sx={{ ml: 0.5, bgcolor: 'action.hover' }}
              title="Tutup Panel"
            >
              <CloseIcon fontSize="small" />
            </IconButton>
          )}
        </Box>
      </Grid>
      <Grid item xs={12} sx={{ pt: 1 }}>
        <Typography
          variant="h3"
          sx={{
            fontWeight: 800,
            fontSize: '1.25rem',
            lineHeight: 1.4,
            mb: workOrder?.description ? 1.5 : 0.5,
            color: 'text.primary'
          }}
        >
          {cleanWOTitle(workOrder?.title)}
        </Typography>
        {workOrder?.description && (
          <Box
            sx={{
              p: 1.75,
              borderRadius: 2,
              border: '1px solid',
              borderColor: 'divider',
              backgroundColor: (theme) =>
                theme.palette.mode === 'dark'
                  ? 'rgba(255,255,255,0.03)'
                  : 'rgba(0,0,0,0.02)',
              borderLeft: '4px solid',
              borderLeftColor: 'primary.main'
            }}
          >
            <Typography
              variant="caption"
              sx={{
                fontWeight: 700,
                color: 'text.secondary',
                textTransform: 'uppercase',
                letterSpacing: '0.04em',
                display: 'block',
                mb: 0.5
              }}
            >
              {t('description')}
            </Typography>
            <Typography
              variant="body2"
              color="text.primary"
              sx={{
                whiteSpace: 'pre-wrap',
                lineHeight: 1.6,
                fontWeight: 500,
                fontSize: '0.875rem'
              }}
            >
              {workOrder.description}
            </Typography>
          </Box>
        )}
      </Grid>
      <Divider />
      <Grid item xs={12}>
        <FolderTabsContainer>
          <FolderTabs
            onChange={handleTabsChange}
            value={currentTab}
            variant="scrollable"
            scrollButtons="auto"
          >
            {tabs.map((tab) => (
              <FolderTab key={tab.value} label={tab.label} value={tab.value} />
            ))}
          </FolderTabs>
        </FolderTabsContainer>
      </Grid>
      <Grid item xs={12}>
        {currentTab === 'details' && (
          <Box>
            {/* Ringkasan proses (stepper tahapan Work Order) */}
            <Card sx={{ p: 2, mb: 2 }}>
              <Typography
                variant="caption"
                sx={{
                  color: 'text.secondary',
                  display: 'block',
                  fontWeight: 700,
                  letterSpacing: '0.04em',
                  mb: 1,
                  textTransform: 'uppercase'
                }}
              >
                {t('process_summary') || 'Proses'}
              </Typography>
              <Stepper
                activeStep={isTerminated ? 0 : stageIndex}
                alternativeLabel
                sx={{
                  '& .MuiStepLabel-label': { fontSize: 11 },
                  '& .MuiStepIcon-root': { fontSize: 20 }
                }}
              >
                {processStages.map((s) => (
                  <Step key={s}>
                    <StepLabel>{t(s)}</StepLabel>
                  </Step>
                ))}
              </Stepper>
              {isTerminated && (
                <Alert severity="error" sx={{ mt: 1 }}>
                  {workOrder?.status === 'REJECTED'
                    ? t('work_order_rejected')
                    : t('work_order_cancelled')}
                </Alert>
              )}
            </Card>
            <Grid container spacing={2}>
              <Grid item xs={12}>
                <Box
                  sx={{
                    display: 'flex',
                    flexWrap: 'wrap',
                    justifyContent: 'space-between',
                    alignItems: 'center',
                    gap: 1.5,
                    p: 1.5,
                    borderRadius: 2,
                    backgroundColor: 'background.paper',
                    border: '1px solid',
                    borderColor: 'divider',
                    boxShadow: '0 1px 3px rgba(0,0,0,0.04)'
                  }}
                >
                  <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                    <Typography
                      variant="caption"
                      sx={{
                        fontWeight: 700,
                        color: 'text.secondary',
                        textTransform: 'uppercase',
                        letterSpacing: '0.04em'
                      }}
                    >
                      Status:
                    </Typography>
                    {changingStatus ? (
                      <Box sx={{ display: 'flex', alignItems: 'center', px: 2 }}>
                        <CircularProgress size="1.2rem" />
                      </Box>
                    ) : (
                      <Select
                        size="small"
                        onChange={(event) => {
                          if (event.target.value === 'COMPLETE') {
                            if (canComplete()) {
                              if (
                                generalPreferences.askFeedBackOnWOClosed ||
                                workOrder.requiredSignature
                              ) {
                                let error;
                                if (workOrder.requiredSignature) {
                                  if (!hasFeature(PlanFeature.SIGNATURE)) {
                                    error =
                                      'Signature on Work Order completion is not available in your current subscription plan.';
                                  }
                                }
                                if (error) {
                                  showSnackBar(t(error), 'error');
                                } else {
                                  setOpenCompleteModal(true);
                                  return;
                                }
                              }
                            } else return;
                          }
                          setChangingStatus(true);
                          dispatch(
                            changeWorkOrderStatus(workOrder?.id, {
                              status: event.target.value
                            })
                          ).finally(() => setChangingStatus(false));
                        }}
                        disabled={
                          !hasEditPermission(
                            PermissionEntity.WORK_ORDERS,
                            workOrder
                          )
                        }
                        value={workOrder.status}
                        sx={{
                          fontWeight: 700,
                          fontSize: '0.8rem',
                          height: 34,
                          borderRadius: 1.5,
                          ...(workOrder.status === 'COMPLETE' ||
                          workOrder.status === 'VERIFIED' ||
                          workOrder.status === 'CLOSED'
                            ? {
                                backgroundColor: theme.colors.success.main,
                                color: 'white',
                                '.MuiSvgIcon-root': { fill: 'white !important' }
                              }
                            : workOrder.status === 'IN_PROGRESS' ||
                              workOrder.status === 'APPROVED' ||
                              workOrder.status === 'SCHEDULED'
                            ? {
                                backgroundColor: theme.colors.primary.main,
                                color: 'white',
                                '.MuiSvgIcon-root': { fill: 'white !important' }
                              }
                            : workOrder.status === 'ON_HOLD' ||
                              workOrder.status === 'PLANNED'
                            ? {
                                backgroundColor: theme.colors.warning.main,
                                color: 'white',
                                '.MuiSvgIcon-root': { fill: 'white !important' }
                              }
                            : workOrder.status === 'REJECTED' ||
                              workOrder.status === 'CANCELLED'
                            ? {
                                backgroundColor: theme.colors.error.main,
                                color: 'white',
                                '.MuiSvgIcon-root': { fill: 'white !important' }
                              }
                            : {
                                backgroundColor: 'action.selected',
                                color: 'text.primary'
                              })
                        }}
                      >
                        {workOrderStatuses.map((workOrderStatus, index) => (
                          <MenuItem
                            key={index}
                            value={workOrderStatus}
                            sx={{ fontSize: '0.825rem', fontWeight: 600 }}
                          >
                            {t(workOrderStatus)}
                          </MenuItem>
                        ))}
                      </Select>
                    )}
                  </Box>
                  <Box>
                    <Button
                      size="small"
                      startIcon={
                        controllingTime ? (
                          <CircularProgress size="0.9rem" color="inherit" />
                        ) : (
                          <TimerTwoToneIcon fontSize="small" />
                        )
                      }
                      disabled={
                        controllingTime ||
                        !hasEditPermission(
                          PermissionEntity.WORK_ORDERS,
                          workOrder
                        )
                      }
                      onClick={() => {
                        setControllingTime(true);
                        dispatch(controlTimer(!runningTimer, workOrder.id))
                          .catch((err) =>
                            showSnackBar(getErrorMessage(err), 'error')
                          )
                          .finally(() => setControllingTime(false));
                      }}
                      variant={runningTimer ? 'contained' : 'outlined'}
                      color={runningTimer ? 'error' : 'primary'}
                      sx={{
                        height: 34,
                        fontWeight: 700,
                        fontSize: '0.8rem',
                        borderRadius: 1.5,
                        px: 1.75
                      }}
                    >
                      {runningTimer
                        ? t('timer_running')
                        : t('run_timer') +
                          ' - ' +
                          durationToHours(primaryTime?.duration)}
                    </Button>
                  </Box>
                </Box>
              </Grid>
              {workOrder.image && (
                <Grid
                  item
                  xs={12}
                  lg={12}
                  display="flex"
                  justifyContent="center"
                >
                  <img
                    src={absoluteFileUrl(workOrder.image.url)}
                    style={{ borderRadius: 8, height: 220, cursor: 'pointer', objectFit: 'cover' }}
                    onClick={() => {
                      setImageState([absoluteFileUrl(workOrder.image.url)], absoluteFileUrl(workOrder.image.url));
                    }}
                  />
                </Grid>
              )}
              {detailsFieldsToRender(workOrder).map((field, index) => (
                <BasicField key={index} {...field} />
              ))}
              {(workOrder as any).requestId && (
                <DetailTile label={t('dari_pengajuan')}>
                  <Link
                    variant="body2"
                    fontWeight={700}
                    underline="hover"
                    href={getPublicRequestUrl((workOrder as any).requestId)}
                  >
                    {`Pengajuan #${(workOrder as any).requestId}`}
                  </Link>
                </DetailTile>
              )}
              {workOrder.primaryUser && (
                <DetailTile label={t('primary_worker')}>
                  <Link
                    variant="body2"
                    fontWeight={700}
                    underline="hover"
                    href={getUserUrl(workOrder.primaryUser.id)}
                  >
                    {getUserNameById(workOrder.primaryUser.id)}
                  </Link>
                </DetailTile>
              )}
              {(workOrder.parentRequest || workOrder.createdBy) && (
                <DetailTile
                  label={
                    workOrder.parentRequest
                      ? t('approved_by')
                      : t('created_by')
                  }
                >
                  <Link
                    variant="body2"
                    fontWeight={700}
                    underline="hover"
                    href={getUserUrl(workOrder.createdBy)}
                  >
                    {getUserNameById(workOrder.createdBy)}
                  </Link>
                </DetailTile>
              )}
              {workOrder.parentPreventiveMaintenance && (
                <DetailTile label={t('preventive_maintenance')}>
                  <Link
                    variant="body2"
                    fontWeight={700}
                    underline="hover"
                    href={getPreventiveMaintenanceUrl(
                      workOrder.parentPreventiveMaintenance.id
                    )}
                  >
                    {workOrder.parentPreventiveMaintenance.name}
                  </Link>
                </DetailTile>
              )}
              {workOrder.status === 'COMPLETE' && (
                <>
                  {workOrder.completedBy && (
                    <DetailTile label={t('completed_by')}>
                      <Link
                        variant="body2"
                        fontWeight={700}
                        underline="hover"
                        href={getUserUrl(workOrder.completedBy)}
                      >
                        {resolveUserName(workOrder.completedBy)}
                      </Link>
                    </DetailTile>
                  )}
                  <DetailTile label={t('completed_on')}>
                    <Typography variant="body2" fontWeight={700}>
                      {getFormattedDate(workOrder.completedOn)}
                    </Typography>
                  </DetailTile>
                  {workOrder.feedback && (
                    <DetailTile label={t('feedback')}>
                      <Typography variant="body2" fontWeight={600}>
                        {workOrder.feedback}
                      </Typography>
                    </DetailTile>
                  )}
                  {workOrder.signature && (
                    <DetailTile label={t('signature')}>
                      <img
                        src={workOrder.signature}
                        style={{
                          borderRadius: 5,
                          height: 70,
                          cursor: 'pointer'
                        }}
                        onClick={() => {
                          setImageState(
                            [workOrder.signature],
                            workOrder.signature
                          );
                        }}
                      />
                    </DetailTile>
                  )}
                </>
              )}
              {workOrder.parentRequest && (
                <DetailTile label={t('requested_by')}>
                  <Link
                    variant="body2"
                    fontWeight={700}
                    underline="hover"
                    href={getUserUrl(workOrder.parentRequest.createdBy)}
                  >
                    {getUserNameById(workOrder.parentRequest.createdBy)}
                  </Link>
                </DetailTile>
              )}
              {primaryTime && (
                <DetailTile label={t('time')}>
                  {openEditPrimaryTime ? (
                    <Stack direction="row" spacing={1} alignItems="center">
                      <TextField
                        size="small"
                        value={primaryTimeHours}
                        type="number"
                        onChange={(event) =>
                          setPrimaryTimeHours(Number(event.target.value))
                        }
                      />
                      <Typography variant="caption">h</Typography>
                      <TextField
                        size="small"
                        value={primaryTimeMinutes}
                        type="number"
                        InputProps={{ inputProps: { min: 0, max: 59 } }}
                        onChange={(event) =>
                          setPrimaryTimeMinutes(Number(event.target.value))
                        }
                      />
                      <Typography variant="caption">m</Typography>
                      {savingPrimaryTime ? (
                        <CircularProgress size="1rem" />
                      ) : (
                        <IconButton
                          size="small"
                          disabled={savingPrimaryTime}
                          onClick={onSavePrimaryTime}
                        >
                          <CheckTwoToneIcon fontSize="small" color={'primary'} />
                        </IconButton>
                      )}
                      <IconButton size="small" onClick={() => setOpenEditPrimaryTime(false)}>
                        <CloseIcon fontSize="small" color={'error'} />
                      </IconButton>
                    </Stack>
                  ) : (
                    <Typography
                      variant="body2"
                      fontWeight={700}
                      style={{ cursor: 'pointer' }}
                      onClick={() => setOpenEditPrimaryTime(true)}
                      color="primary"
                    >
                      {durationToHours(primaryTime?.duration)}
                    </Typography>
                  )}
                </DetailTile>
              )}
              <DetailTile label={t('assigned_to')}>
                {workOrder.assignedTo?.length ? (
                  workOrder.assignedTo.map((user) => (
                    <Box key={user.id}>
                      <Link
                        href={getUserUrl(user.id)}
                        variant="body2"
                        fontWeight={700}
                        underline="hover"
                      >{`${user.firstName} ${user.lastName}`}</Link>
                    </Box>
                  ))
                ) : (
                  <Typography
                    variant="body2"
                    fontWeight={500}
                    color="text.disabled"
                  >
                    -
                  </Typography>
                )}
              </DetailTile>
              {!!workOrder.customers?.length && (
                <DetailTile label={t('customers')}>
                  {workOrder.customers.map((customer) => (
                    <Box key={customer.id}>
                      <Link
                        href={`/app/vendors-customers/customers/${customer.id}`}
                        variant="body2"
                        fontWeight={700}
                        underline="hover"
                      >
                        {customer.name}
                      </Link>
                    </Box>
                  ))}
                </DetailTile>
              )}
            </Grid>
            {!!currentTasks.length && (
              <Box>
                <Divider sx={{ mt: 2 }} />
                <Tasks
                  tasksProps={currentTasks}
                  workOrderId={workOrder?.id}
                  handleZoomImage={setImageState}
                  disabled={
                    !hasEditPermission(PermissionEntity.WORK_ORDERS, workOrder)
                  }
                />
              </Box>
            )}
            <Box>
              <Divider sx={{ mt: 2 }} />
              <TimeSection
                workOrder={workOrder}
                labors={labors}
                loading={loadingLabors[workOrder.id]}
              />
            </Box>
            <Box>
              <Divider sx={{ mt: 2 }} />
              <CostSection
                workOrder={workOrder}
                additionalCosts={additionalCosts}
                loading={loadingCosts[workOrder.id]}
              />
            </Box>
            <Box>
              <Divider sx={{ mt: 2 }} />
              <Typography sx={{ mt: 2, mb: 1 }} variant="h3">
                {t('parts')}
              </Typography>
              {loadingPartQuantities[workOrder.id] ? (
                <Stack width={'100%'} alignItems={'center'}>
                  <CircularProgress />
                </Stack>
              ) : (
                <Fragment>
                  <PartQuantitiesList
                    partQuantities={partQuantities}
                    disabled={
                      !hasEditPermission(
                        PermissionEntity.WORK_ORDERS,
                        workOrder
                      )
                    }
                    onChange={debouncedPartQuantityChange}
                  />
                  {hasEditPermission(
                    PermissionEntity.WORK_ORDERS,
                    workOrder
                  ) && (
                    <SelectParts
                      selected={partQuantities.map(
                        (partQuantity) => partQuantity.part.id
                      )}
                      onChange={(selectedParts) => {
                        dispatch(
                          editWOPartQuantities(
                            workOrder.id,
                            selectedParts.map((part) => part.id)
                          )
                        ).catch((error) =>
                          showSnackBar(t('not_enough_part'), 'error')
                        );
                      }}
                    />
                  )}
                </Fragment>
              )}
            </Box>
            <Box>
              <Divider sx={{ mt: 2 }} />
              <Typography sx={{ mt: 2, mb: 1 }} variant="h3">
                Sparepart Terpakai
              </Typography>
              <WorkOrderPartUsage workOrderId={workOrder.id} />
            </Box>
            <Box>
              <Divider sx={{ mt: 2 }} />
              <Typography sx={{ mt: 2, mb: 1 }} variant="h3">
                {t('links')}
              </Typography>
              {loadingRelations[workOrder.id] ? (
                <Stack width={'100%'} alignItems={'center'}>
                  <CircularProgress />
                </Stack>
              ) : (
                <Fragment>
                  <List>
                    {Object.entries(
                      groupRelations(currentWorkOrderRelations)
                    ).map(
                      ([relationType, relations]) =>
                        !!relations.length && (
                          <Box key={relationType}>
                            <ListSubheader
                              sx={{ fontWeight: 'bold', fontSize: 20 }}
                            >
                              {t(relationType)}
                            </ListSubheader>
                            {relations.map((relation) => (
                              <ListItem
                                key={relation.id}
                                secondaryAction={
                                  <Box
                                    sx={{
                                      display: 'flex',
                                      flexDirection: 'row',
                                      alignItems: 'center',
                                      justifyContent: 'flex-end'
                                    }}
                                  >
                                    <IconButton
                                      sx={{ ml: 1 }}
                                      onClick={() =>
                                        dispatch(
                                          deleteRelation(
                                            workOrder.id,
                                            relation.id
                                          )
                                        )
                                      }
                                    >
                                      <DeleteTwoToneIcon
                                        fontSize="small"
                                        color="error"
                                      />
                                    </IconButton>
                                  </Box>
                                }
                              >
                                <ListItemText
                                  primary={
                                    <Stack
                                      direction={'row'}
                                      spacing={1}
                                      onClick={() =>
                                        relation?.workOrder?.id &&
                                        navigate(
                                          getWorkOrderUrl(relation.workOrder.id)
                                        )
                                      }
                                      sx={{ cursor: 'pointer' }}
                                    >
                                      <Typography variant="h6">
                                        {relation?.workOrder?.title ?? '-'}
                                      </Typography>
                                      <LabelWrapper
                                        sx={{
                                          background:
                                            relation?.workOrder?.status ===
                                            'IN_PROGRESS'
                                              ? theme.colors.success.main
                                              : relation?.workOrder?.status ===
                                                'ON_HOLD'
                                              ? theme.colors.warning.main
                                              : relation?.workOrder?.status ===
                                                'COMPLETE'
                                              ? theme.colors.primary.main
                                              : theme.colors.alpha.black[30],
                                          color: 'white'
                                        }}
                                      >
                                        {t(relation.workOrder.status)}
                                      </LabelWrapper>
                                    </Stack>
                                  }
                                  secondary={getFormattedDate(
                                    relation.workOrder.createdAt
                                  )}
                                />
                              </ListItem>
                            ))}
                          </Box>
                        )
                    )}
                  </List>
                  {hasEditPermission(
                    PermissionEntity.WORK_ORDERS,
                    workOrder
                  ) && (
                    <Button
                      onClick={() => setOpenLinkModal(true)}
                      variant="outlined"
                      sx={{ mt: 1 }}
                    >
                      {t('link_wo')}
                    </Button>
                  )}
                </Fragment>
              )}
            </Box>
            <Box>
              <Divider sx={{ mt: 2 }} />
              <Typography sx={{ mt: 2, mb: 1 }} variant="h3">
                {t('files')}
              </Typography>
              {!!workOrder?.files?.length ? (
                <FilesList
                  confirmMessage={t('confirm_delete_file_wo')}
                  removeDisabled={
                    !hasEditPermission(PermissionEntity.WORK_ORDERS, workOrder)
                  }
                  files={workOrder.files}
                  onRemove={(id: number) => {
                    dispatch(removeFileFromWorkOrder(workOrder.id, id));
                  }}
                />
              ) : (
                <Typography sx={{ color: theme.colors.alpha.black[70] }}>
                  {t('no_file_linked_to_wo')}
                </Typography>
              )}
              {hasEditPermission(PermissionEntity.WORK_ORDERS, workOrder) && (
                <Button
                  onClick={() => setOpenAddFileModal(true)}
                  variant="outlined"
                  sx={{ mt: 1 }}
                >
                  {t('add_file')}
                </Button>
              )}
            </Box>
          </Box>
        )}
        {currentTab == 'comments' && (
          <CommentsSection
            disabled={
              !hasEditPermission(PermissionEntity.WORK_ORDERS, workOrder)
            }
            workOrderId={workOrder.id}
            commentId={commentId}
          />
        )}
        {currentTab == 'history' && (
          <Box sx={{ p: 1.5 }}>
            {currentWorkOrderHistories.length === 0 ? (
              <Typography color="text.secondary" variant="body2">
                {t('no_work_order_history') || 'Belum ada riwayat perubahan status.'}
              </Typography>
            ) : (
              currentWorkOrderHistories.map((hist, idx) => (
                <Box
                  key={`${hist.id}-${idx}`}
                  sx={{ display: 'flex', gap: 1.5, pb: idx === currentWorkOrderHistories.length - 1 ? 0 : 2 }}
                >
                  <Box
                    sx={{
                      alignItems: 'center',
                      display: 'flex',
                      flexDirection: 'column',
                      flexShrink: 0
                    }}
                  >
                    <Box
                      sx={{
                        bgcolor: 'primary.main',
                        borderRadius: '50%',
                        height: 10,
                        mt: 0.5,
                        width: 10
                      }}
                    />
                    {idx !== currentWorkOrderHistories.length - 1 && (
                      <Box
                        sx={{
                          bgcolor: 'divider',
                          flex: 1,
                          minHeight: 28,
                          width: 2
                        }}
                      />
                    )}
                  </Box>
                  <Box sx={{ pb: 0.5 }}>
                    <Typography variant="body2" sx={{ fontWeight: 700 }}>
                      {hist.action || hist.name || t('history')}
                    </Typography>
                    <Typography variant="caption" color="text.secondary">
                      {hist.createdAt
                        ? new Date(hist.createdAt).toLocaleString('id-ID')
                        : '-'}
                    </Typography>
                  </Box>
                </Box>
              ))
            )}
          </Box>
        )}
      </Grid>
      <AddFileModal
        open={openAddFileModal}
        onClose={() => setOpenAddFileModal(false)}
        workOrderId={workOrder.id}
      />
      <LinkModal
        open={openLinkModal}
        onClose={() => setOpenLinkModal(false)}
        workOrderId={workOrder.id}
      />
      {isImageViewerOpen && (
        <div style={{ zIndex: 100 }}>
          <ImageViewer
            src={currentImages}
            currentIndex={currentImages.findIndex(
              (image) => image === currentImage
            )}
            onClose={() => setIsImageViewerOpen(false)}
            disableScroll={true}
            backgroundStyle={{
              backgroundColor: 'rgba(0,0,0,0.9)'
            }}
            closeOnClickOutside={true}
          />
        </div>
      )}
      <ReportConfigModal
        open={openReportConfigModal}
        onClose={() => setOpenReportConfigModal(false)}
        workOrderId={workOrder.id}
      />
      <SendReportModal
        open={openSendReportModal}
        onClose={() => setOpenSendReportModal(false)}
        workOrderId={workOrder.id}
        defaultCustomers={workOrder.customers}
      />
      <CompleteWOModal
        open={openCompleteModal}
        onClose={() => setOpenCompleteModal(false)}
        fieldsConfig={{
          feedback: generalPreferences.askFeedBackOnWOClosed,
          signature: workOrder.requiredSignature
        }}
        onComplete={onCompleteWO}
      />
      <Menu anchorEl={anchorEl} open={openMenu} onClose={handleCloseMenu}>
        <MenuItem
          onClick={() => {
            setOpenLinkModal(true);
            handleCloseMenu();
          }}
        >
          <Stack spacing={2} direction="row">
            <LinkTwoToneIcon />
            <Typography variant="h6">{t('link')}</Typography>
          </Stack>
        </MenuItem>
        <MenuItem disabled={generatingReport} onClick={onGenerateReport}>
          <Stack spacing={2} direction="row">
            {generatingReport ? (
              <CircularProgress size="1rem" />
            ) : (
              <PictureAsPdfTwoToneIcon />
            )}
            <Typography variant="h6">{t('pdf_report')}</Typography>
          </Stack>
        </MenuItem>
        <MenuItem onClick={onEmailContractors}>
          <Stack spacing={2} direction="row">
            <EmailTwoToneIcon />
            <Typography variant="h6">{t('email_contractors')}</Typography>
          </Stack>
        </MenuItem>
        {hasCreatePermission(PermissionEntity.WORK_ORDERS) && (
          <MenuItem
            onClick={() => {
              onCopy(workOrder);
              handleCloseMenu();
            }}
          >
            <Stack spacing={2} direction="row">
              <ContentCopyTwoTone />
              <Typography variant="h6">{t('copy_wo')}</Typography>
            </Stack>
          </MenuItem>
        )}
        <MenuItem onClick={onArchive}>
          <Stack spacing={2} direction="row">
            <ArchiveTwoToneIcon />
            <Typography variant="h6">{t('archive')}</Typography>
          </Stack>
        </MenuItem>
      </Menu>
    </Grid>
  );
}
