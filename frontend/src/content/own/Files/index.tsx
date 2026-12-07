import { Helmet } from 'react-helmet-async';
import {
  Box,
  Button,
  Chip,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Grid,
  IconButton,
  Stack,
  Tooltip,
  Typography
} from '@mui/material';
import {
  FolderTab,
  FolderTabCard,
  FolderTabs,
  FolderTabsContainer
} from 'src/components/FolderTabs';
import FolderOpenTwoToneIcon from '@mui/icons-material/FolderOpenTwoTone';
import { useTranslation } from 'react-i18next';
import { useContext, useEffect, useState } from 'react';
import DeleteTwoToneIcon from '@mui/icons-material/DeleteTwoTone';
import EditTwoToneIcon from '@mui/icons-material/EditTwoTone';
import FileDownloadTwoToneIcon from '@mui/icons-material/FileDownloadTwoTone';
import VisibilityTwoToneIcon from '@mui/icons-material/VisibilityTwoTone';
import CloseTwoToneIcon from '@mui/icons-material/CloseTwoTone';
import CustomDatagrid2, {
  CustomDatagridColumn2
} from '../components/CustomDatagrid2';
import AddTwoToneIcon from '@mui/icons-material/AddTwoTone';
import { compactButtonSx } from 'src/theme/compactControls';
import { CompanySettingsContext } from '../../../contexts/CompanySettingsContext';
import { useDispatch, useSelector } from '../../../store';
import {
  addFiles,
  clearSingleFile,
  deleteFile,
  editFile,
  getFiles,
  getSingleFile
} from '../../../slices/file';
import { IField } from '../type';
import Form from '../components/form';
import * as Yup from 'yup';
import File from '../../../models/owns/file';
import useAuth from '../../../hooks/useAuth';
import { PermissionEntity } from '../../../models/owns/role';
import PermissionErrorMessage from '../components/feedback/PermissionErrorMessage';
import { PlanFeature } from '../../../models/owns/subscriptionPlan';
import FeatureErrorMessage from '../components/feedback/FeatureErrorMessage';
import ConfirmDialog from '../components/feedback/ConfirmDialog';
import { CustomSnackBarContext } from '../../../contexts/CustomSnackBarContext';
import NoRowsMessageWrapper from '../components/feedback/NoRowsMessageWrapper';
import { useParams } from 'react-router-dom';
import { SearchCriteria } from '../../../models/owns/page';
import { isNumeric } from '../../../utils/validators';
import { createColumnHelper } from '@tanstack/react-table';
import useTableState from '../../../hooks/useTableState';
import useTitle from 'src/hooks/useTitle';

function Files() {
  const { t }: { t: any } = useTranslation();
  const { getFormattedDate, getUserNameById } = useContext(
    CompanySettingsContext
  );
  const { showSnackBar } = useContext(CustomSnackBarContext);
  const { files, loadingGet, singleFile } = useSelector((state) => state.files);
  const [openDrawerFromUrl, setOpenDrawerFromUrl] = useState<boolean>(false);
  const [criteria, setCriteria] = useState<SearchCriteria>({
    filterFields: [],
    pageSize: 10,
    pageNum: 0,
    direction: 'DESC'
  });
  const { fileId } = useParams();
  const [openAddModal, setOpenAddModal] = useState<boolean>(false);
  const [openUpdateModal, setOpenUpdateModal] = useState<boolean>(false);
  const [openDelete, setOpenDelete] = useState<boolean>(false);
  const [currentFile, setCurrentFile] = useState<File>();
  const [previewFile, setPreviewFile] = useState<File | null>(null);

  const handleDownload = (file: File) => {
    const downloadUrl = `${file.url}?download=1`;
    const link = document.createElement('a');
    link.href = downloadUrl;
    link.download = file.name || 'file';
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
  };

  const fieldMapping: Record<string, string> = {
    id: 'id',
    name: 'name',
    createdBy: 'createdBy',
    createdAt: 'createdAt'
  };

  // Use the table state hook for TanStack Table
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
    prefix: 'files',
    initialSorting: [],
    initialPagination: {
      pageSize: criteria.pageSize,
      pageIndex: criteria.pageNum
    },
    setCriteria,
    fieldMapping
  });
  const handleOpenDelete = (id: number) => {
    setCurrentFile(files.content.find((file) => file.id === id));
    setOpenDelete(true);
  };
  const handleDelete = (id: number) => {
    dispatch(deleteFile(id)).then(onDeleteSuccess).catch(onDeleteFailure);
    setOpenDelete(false);
  };

  const handleRename = (id: number) => {
    setCurrentFile(files.content.find((file) => file.id === id));
    setOpenUpdateModal(true);
  };
  const onDeleteSuccess = () => {
    showSnackBar(t('file_delete_success'), 'success');
  };
  const onDeleteFailure = (err) =>
    showSnackBar(t('file_delete_failure'), 'error');

  const {
    hasViewPermission,
    hasEditPermission,
    hasCreatePermission,
    hasDeletePermission,
    hasFeature
  } = useAuth();
  const dispatch = useDispatch();
  useTitle(t('files'));

  useEffect(() => {
    if (fileId && isNumeric(fileId)) {
      dispatch(getSingleFile(Number(fileId)));
    }
  }, [fileId]);

  useEffect(() => {
    if (hasViewPermission(PermissionEntity.FILES)) dispatch(getFiles(criteria));
  }, [criteria]);

  //see changes in ui on edit
  useEffect(() => {
    if (singleFile || files.content.length) {
      const currentInContent = files.content.find(
        (file) => file.id === currentFile?.id
      );
      const updatedFile = currentInContent ?? singleFile;
      if (updatedFile) {
        if (openDrawerFromUrl) {
          setCurrentFile(updatedFile);
        } else {
          //TODO
          // handleOpenDrawer(updatedFile);
          setOpenDrawerFromUrl(true);
        }
      }
    }
    return () => {
      dispatch(clearSingleFile());
    };
  }, [singleFile, files]);

  const columnHelper = createColumnHelper<File>();

  const columns: CustomDatagridColumn2<File>[] = [
    columnHelper.accessor('id', {
      id: 'id',
      header: () => t('id'),
      cell: (info) => info.getValue() || '',
      size: 80
    }),
    columnHelper.accessor('name', {
      id: 'name',
      header: () => t('name'),
      cell: (info) => (
        <Box
          onClick={(e) => {
            e.stopPropagation();
            setPreviewFile(info.row.original);
          }}
          sx={{
            fontWeight: 'bold',
            cursor: 'pointer',
            color: 'primary.main',
            '&:hover': { textDecoration: 'underline' }
          }}
        >
          {info.getValue()}
        </Box>
      ),
      size: 220
    }),
    columnHelper.accessor('linkedEntity', {
      id: 'linkedEntity',
      header: () => t('linked_entity', 'Terkait Dengan'),
      cell: (info) => {
        const val = info.getValue();
        if (!val) {
          return (
            <Typography variant="body2" color="text.secondary">
              -
            </Typography>
          );
        }
        return (
          <Chip
            size="small"
            label={val}
            variant="outlined"
            color="primary"
            sx={{ fontWeight: 600, fontSize: '0.75rem' }}
          />
        );
      },
      size: 200
    }),
    columnHelper.accessor('createdBy', {
      id: 'createdBy',
      header: () => t('uploaded_by'),
      cell: (info) => getUserNameById(info.getValue()),
      size: 150
    }),
    columnHelper.accessor('createdAt', {
      id: 'createdAt',
      header: () => t('uploaded_on'),
      cell: (info) => getFormattedDate(info.getValue()),
      size: 150
    }),
    columnHelper.display({
      id: 'actions',
      header: () => t('actions'),
      cell: (info) => {
        const file = info.row.original;
        const canEdit = hasEditPermission(PermissionEntity.FILES, file);
        const canDelete = hasDeletePermission(PermissionEntity.FILES, file);

        return (
          <Stack direction="row" spacing={0.5} alignItems="center">
            <Tooltip title={t('preview', 'Preview')}>
              <IconButton
                size="small"
                color="info"
                onClick={(e) => {
                  e.stopPropagation();
                  setPreviewFile(file);
                }}
              >
                <VisibilityTwoToneIcon fontSize="small" />
              </IconButton>
            </Tooltip>
            <Tooltip title={t('download', 'Unduh')}>
              <IconButton
                size="small"
                color="primary"
                onClick={(e) => {
                  e.stopPropagation();
                  handleDownload(file);
                }}
              >
                <FileDownloadTwoToneIcon fontSize="small" />
              </IconButton>
            </Tooltip>
            {canEdit && (
              <Tooltip title={t('edit', 'Edit')}>
                <IconButton
                  size="small"
                  color="secondary"
                  onClick={(e) => {
                    e.stopPropagation();
                    handleRename(file.id);
                  }}
                >
                  <EditTwoToneIcon fontSize="small" />
                </IconButton>
              </Tooltip>
            )}
            {canDelete && (
              <Tooltip title={t('delete', 'Hapus')}>
                <IconButton
                  size="small"
                  color="error"
                  onClick={(e) => {
                    e.stopPropagation();
                    handleOpenDelete(file.id);
                  }}
                >
                  <DeleteTwoToneIcon fontSize="small" />
                </IconButton>
              </Tooltip>
            )}
          </Stack>
        );
      },
      size: 160
    })
  ];
  const fields: Array<IField> = [
    {
      name: 'files',
      type: 'file',
      label: t('files'),
      fileType: 'file',
      multiple: true
    }
  ];
  const updateFields: Array<IField> = [
    {
      name: 'name',
      type: 'text',
      label: t('name'),
      required: true
    }
  ];
  const shape = {
    files: Yup.array().required(t('required_files'))
  };
  const updateShape = {
    name: Yup.string().required(t('required_file_name'))
  };
  const renderAddModal = () => {
    return (
      <Dialog
        fullWidth
        maxWidth="sm"
        open={openAddModal}
        onClose={() => setOpenAddModal(false)}
      >
        <DialogTitle
          sx={{
            p: 3
          }}
        >
          <Typography variant="h4" gutterBottom>
            {t('add_files')}
          </Typography>
        </DialogTitle>
        <DialogContent
          dividers
          sx={{
            p: 3
          }}
        >
          <Form
            fields={fields}
            validation={Yup.object().shape(shape)}
            submitText={t('add')}
            values={{}}
            onChange={({ field, e }) => {}}
            onSubmit={async (values) => {
              return dispatch(addFiles(values.files)).then(() =>
                setOpenAddModal(false)
              );
            }}
          />
        </DialogContent>
      </Dialog>
    );
  };
  const renderPreviewModal = () => {
    if (!previewFile) return null;
    const isImage =
      previewFile.type === 'IMAGE' ||
      /\.(jpg|jpeg|png|gif|webp|svg)$/i.test(previewFile.name);
    const isPdf = /\.pdf$/i.test(previewFile.name);

    return (
      <Dialog
        fullWidth
        maxWidth="md"
        open={Boolean(previewFile)}
        onClose={() => setPreviewFile(null)}
      >
        <DialogTitle
          sx={{
            p: 2,
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between'
          }}
        >
          <Typography variant="h5" sx={{ fontWeight: 700 }}>
            {previewFile.name}
          </Typography>
          <IconButton size="small" onClick={() => setPreviewFile(null)}>
            <CloseTwoToneIcon />
          </IconButton>
        </DialogTitle>
        <DialogContent
          dividers
          sx={{
            p: 2,
            display: 'flex',
            justifyContent: 'center',
            alignItems: 'center',
            minHeight: 350,
            bgcolor: 'background.default'
          }}
        >
          {isImage ? (
            <Box
              component="img"
              src={previewFile.url}
              alt={previewFile.name}
              sx={{
                maxWidth: '100%',
                maxHeight: '70vh',
                objectFit: 'contain',
                borderRadius: 1
              }}
            />
          ) : isPdf ? (
            <Box
              component="iframe"
              src={previewFile.url}
              title={previewFile.name}
              sx={{
                width: '100%',
                height: '70vh',
                border: 'none',
                borderRadius: 1
              }}
            />
          ) : (
            <Stack spacing={2} alignItems="center" py={4}>
              <Typography variant="h4" color="text.secondary">
                {previewFile.name}
              </Typography>
              {previewFile.linkedEntity && (
                <Chip
                  label={`Terkait: ${previewFile.linkedEntity}`}
                  color="primary"
                  variant="outlined"
                />
              )}
              <Typography variant="body2" color="text.secondary">
                Pratinjau langsung tidak tersedia untuk format file ini.
              </Typography>
              <Button
                variant="contained"
                startIcon={<FileDownloadTwoToneIcon />}
                onClick={() => handleDownload(previewFile)}
              >
                {t('download', 'Unduh File')}
              </Button>
            </Stack>
          )}
        </DialogContent>
        <DialogActions sx={{ p: 2, justifyContent: 'space-between' }}>
          <Box>
            {previewFile.linkedEntity && (
              <Chip
                size="small"
                label={`Terkait: ${previewFile.linkedEntity}`}
                color="default"
              />
            )}
          </Box>
          <Stack direction="row" spacing={1}>
            <Button
              variant="contained"
              startIcon={<FileDownloadTwoToneIcon />}
              onClick={() => handleDownload(previewFile)}
            >
              {t('download', 'Unduh')}
            </Button>
            <Button color="secondary" onClick={() => setPreviewFile(null)}>
              {t('close', 'Tutup')}
            </Button>
          </Stack>
        </DialogActions>
      </Dialog>
    );
  };

  const renderUpdateModal = () => {
    return (
      <Dialog
        fullWidth
        maxWidth="sm"
        open={openUpdateModal}
        onClose={() => setOpenUpdateModal(false)}
      >
        <DialogTitle
          sx={{
            p: 3
          }}
        >
          <Typography variant="h4" gutterBottom>
            {t('edit_file')}
          </Typography>
        </DialogTitle>
        <DialogContent
          dividers
          sx={{
            p: 3
          }}
        >
          <Form
            fields={updateFields}
            validation={Yup.object().shape(updateShape)}
            submitText={t('save')}
            values={{ ...currentFile }}
            onChange={({ field, e }) => {}}
            onSubmit={async (values) => {
              return dispatch(
                editFile(currentFile.id, { ...currentFile, name: values.name })
              ).then(() => setOpenUpdateModal(false));
            }}
          />
        </DialogContent>
      </Dialog>
    );
  };
  if (hasFeature(PlanFeature.FILE)) {
    if (hasViewPermission(PermissionEntity.FILES))
      return (
        <>
          <Helmet>
            <title>{t('files')}</title>
          </Helmet>
          <Box justifyContent="center" alignItems="stretch" paddingX={4} pt={2}>
            <FolderTabsContainer sx={{ mb: 0, flexWrap: 'wrap', rowGap: 1 }}>
              <FolderTabs value="FILES">
                <FolderTab
                  icon={<FolderOpenTwoToneIcon sx={{ fontSize: 18, mr: 0.75 }} />}
                  iconPosition="start"
                  label={t('files') || 'Berkas'}
                  value="FILES"
                />
              </FolderTabs>

              {hasCreatePermission(PermissionEntity.FILES) && (
                <Box sx={{ pb: 0.75 }}>
                  <Button
                    size="small"
                    startIcon={<AddTwoToneIcon />}
                    onClick={() => setOpenAddModal(true)}
                    variant="contained"
                    sx={compactButtonSx}
                  >
                    {t('file')}
                  </Button>
                </Box>
              )}
            </FolderTabsContainer>

            <FolderTabCard
              sx={{
                py: 2,
                display: 'flex',
                flexDirection: 'column',
                alignItems: 'center',
                justifyContent: 'space-between',
                borderRadius: '0 0 12px 12px'
              }}
            >
              <Box sx={{ width: '98%' }}>
                <CustomDatagrid2
                  columns={columns}
                  data={files.content}
                  loading={loadingGet}
                  pagination={pagination}
                  onPaginationChange={setPagination}
                  totalRows={files.totalElements}
                  pageSizeOptions={[10, 20, 50]}
                  sorting={sorting}
                  onSortingChange={setSorting}
                  columnOrder={columnOrder}
                  onColumnOrderChange={setColumnOrder}
                  columnSizing={columnSizing}
                  onColumnSizingChange={setColumnSizing}
                  columnVisibility={columnVisibility}
                  onColumnVisibilityChange={setColumnVisibility}
                  onRowClick={(row) => setPreviewFile(row)}
                  noRowsMessage={t('noRows.file.message')}
                  noRowsAction={t('noRows.file.action')}
                  enableColumnReordering
                  enableColumnResizing
                  pinnedColumns={pinnedColumns}
                  onPinnedColumnsChange={setPinnedColumns}
                />
              </Box>
            </FolderTabCard>
          </Box>
          <ConfirmDialog
            open={openDelete}
            onCancel={() => {
              setOpenDelete(false);
            }}
            onConfirm={() => handleDelete(currentFile?.id)}
            confirmText={t('to_delete')}
            question={t('confirm_delete_file')}
          />
          {renderAddModal()}
          {renderUpdateModal()}
          {renderPreviewModal()}
        </>
      );
    else return <PermissionErrorMessage message={'no_access_files'} />;
  } else return <FeatureErrorMessage message={'upgrade_files'} />;
}

export default Files;
