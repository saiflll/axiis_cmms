import { createContext, FC, useContext, useEffect } from 'react';
import useAuth from '../hooks/useAuth';
import { addFiles } from '../slices/file';
import { useDispatch, useSelector } from '../store';
import { FileType } from '../models/owns/file';
import { getUsersMini } from '../slices/user';
import { IField } from '../content/own/type';
import * as Yup from 'yup';
import { useTranslation } from 'react-i18next';
import { CustomSnackBarContext } from './CustomSnackBarContext';
import { format } from 'date-fns';
import { utcToZonedTime } from 'date-fns-tz';
import { getErrorMessage } from '../utils/api';

type CompanySettingsContext = {
  getFormattedDate: (dateString: string, hideTime?: boolean) => string;
  uploadFiles: (
    files: any[],
    images: any[],
    hidden?: boolean,
    bypass?: boolean
  ) => Promise<{ id: number; type: FileType }[]>;
  getUserNameById: (id: number) => string | null;
  getWOFieldsAndShapes: (
    defaultFields: Array<IField>,
    defaultShape: { [key: string]: any }
  ) => [Array<IField>, { [key: string]: any }];
  getFormattedCurrency: (amount: number | string) => string;
};

// eslint-disable-next-line @typescript-eslint/no-redeclare
export const CompanySettingsContext = createContext<CompanySettingsContext>(
  {} as CompanySettingsContext
);

export const CompanySettingsProvider: FC = ({ children }) => {
  const { companySettings, getFilteredFields, isAuthenticated } = useAuth();
  const dispatch = useDispatch();
  const { generalPreferences } = companySettings ?? {
    dateFormat: 'DDMMYY',
    currency: { code: 'IDR' },
    timeZone: Intl.DateTimeFormat().resolvedOptions().timeZone
  };
  const { allUsersMini } = useSelector((state) => state.users);
  const { workOrderConfiguration } = companySettings ?? {
    workOrderFieldConfigurations: []
  };
  const { t }: { t: any } = useTranslation();
  const { showSnackBar } = useContext(CustomSnackBarContext);

  const getFormattedDate = (dateString: string, hideTime?: boolean) => {
    if (!dateString) return '';

    const tz = generalPreferences.timeZone;
    const date = utcToZonedTime(new Date(dateString), tz);

    const timeStr = hideTime ? '' : format(date, ' HH:mm');

    if (generalPreferences.dateFormat === 'MMDDYY') {
      return format(date, 'MM/dd/yy') + timeStr;
    } else {
      return format(date, 'dd/MM/yy') + timeStr;
    }
  };
  // Mata uang ditampilkan sebagai Rupiah (id-ID). Bila perusahaan memilih kode
  // lain, angkanya tetap diberi pemisah ribuan agar mudah dibaca.
  const getFormattedCurrency = (amount: number | string): string => {
    const code = generalPreferences.currency?.code ?? 'IDR';
    const value = typeof amount === 'string' ? Number(amount) : amount;
    if (value === null || value === undefined || Number.isNaN(value)) {
      return `${amount} ${code}`;
    }
    const formatted = new Intl.NumberFormat('id-ID', {
      maximumFractionDigits: 2
    }).format(value);
    if (code === 'IDR' || code === 'Rp') return `Rp ${formatted}`;
    const currenciesToReverse = ['$'];
    return currenciesToReverse.includes(code)
      ? `${code} ${formatted}`
      : `${formatted} ${code}`;
  };

  const onUploadError = (err: { message: string }) => {
    // Pesan error tidak selalu JSON (mis. "413 Request Entity Too Large" dari
    // nginx atau error jaringan). JSON.parse langsung akan melempar SyntaxError
    // dan membuat seluruh proses simpan ikut gagal.
    showSnackBar(getErrorMessage(err, 'Upload failed'), 'error');
  };

  const uploadFiles = async (
    files: [],
    images: [],
    hidden?: boolean,
    bypass?: boolean
  ): Promise<{ id: number; type: FileType }[]> => {
    let result: { id: number; type: FileType }[] = [];
    if (files?.length) {
      await dispatch(addFiles(files, 'OTHER', undefined, `${hidden}`, bypass))
        .then((fileIds) => {
          if (Array.isArray(fileIds))
            result = [
              ...fileIds.map((id) => {
                return { id, type: 'OTHER' as const };
              })
            ];
        })
        .catch(onUploadError);
    }
    if (images?.length) {
      await dispatch(addFiles(images, 'IMAGE', undefined, `${hidden}`, bypass))
        .then((images) => {
          if (Array.isArray(images))
            result = [
              ...result,
              ...images.map((imageId) => {
                return { id: imageId, type: 'IMAGE' as const };
              })
            ];
        })
        .catch(onUploadError);
    }
    return result;
  };

  const getUserNameById = (id: number) => {
    const user = allUsersMini.find((user) => user.id === id);
    return user ? `${user.firstName} ${user.lastName}` : null;
  };
  const getWOFieldsAndShapes = (
    defaultFields: Array<IField>,
    defaultShape
  ): [Array<IField>, { [key: string]: any }] => {
    let fields = [...getFilteredFields(defaultFields)];
    let shape = { ...defaultShape };
    const fieldsToConfigure = [
      'asset',
      'description',
      'priority',
      'images',
      'primaryUser',
      'assignedTo',
      'team',
      'location',
      'dueDate',
      'category',
      'purchaseOrder',
      'files',
      'signature'
    ];
    const fieldMap = { images: 'image' };
    fieldsToConfigure.forEach((name) => {
      const trueFieldName = fieldMap[name] || name;
      const fieldConfig =
        workOrderConfiguration.workOrderFieldConfigurations.find(
          (woFC) => woFC.fieldName === name
        );
      const fieldIndexInFields = fields.findIndex(
        (field) => field.name === trueFieldName
      );
      if (fieldIndexInFields !== -1) {
        if (fieldConfig?.fieldType === 'REQUIRED') {
          fields[fieldIndexInFields] = {
            ...fields[fieldIndexInFields],
            required: true
          };
          const requiredMessage = t('required_field');
          let yupSchema;
          switch (fields[fieldIndexInFields].type) {
            case 'text':
              yupSchema = Yup.string().required(requiredMessage).nullable();
              break;
            case 'date':
              yupSchema = Yup.string().required(requiredMessage).nullable();
              break;
            case 'file':
              yupSchema = Yup.array().required(requiredMessage);
              break;
            case 'number':
              yupSchema = Yup.number().required(requiredMessage).nullable();
              break;
            case 'select':
              if (fields[fieldIndexInFields].multiple) {
                yupSchema = Yup.array().required(requiredMessage);
              } else {
                yupSchema = Yup.object().required(requiredMessage).nullable();
              }
              break;
            default:
              yupSchema = Yup.object().required(requiredMessage).nullable();
              break;
          }
          shape[trueFieldName] = yupSchema;
        } else if (fieldConfig?.fieldType === 'HIDDEN') {
          fields.splice(fieldIndexInFields, 1);
        }
      }
    });
    return [fields, shape];
  };
  useEffect(() => {
    if (isAuthenticated) dispatch(getUsersMini(true));
  }, [isAuthenticated]);
  return (
    <CompanySettingsContext.Provider
      value={{
        getFormattedDate,
        uploadFiles,
        getUserNameById,
        getWOFieldsAndShapes,
        getFormattedCurrency
      }}
    >
      {children}
    </CompanySettingsContext.Provider>
  );
};
