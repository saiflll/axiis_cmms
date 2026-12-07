import CompanySettings from './companySettings';
import File from './file';
import { Audit } from './audit';

export interface Company extends Audit {
  logo: File;
  name: string;
  address: string;
  website: string;
  phone: string;
  companySettings: CompanySettings;
  demo: boolean;
}
