import { InputAdornment, TextField } from '@mui/material';
import SearchTwoToneIcon from '@mui/icons-material/SearchTwoTone';
import * as React from 'react';
import { useTranslation } from 'react-i18next';
import { compactTextFieldSx } from 'src/theme/compactControls';

interface OwnProps {
  onChange: (event) => void;
  fullWidth?: boolean;
  /** Gaya ringkas (34px) untuk baris filter di header folder tab. */
  compact?: boolean;
}

export default function SearchInput({
  onChange,
  fullWidth = false,
  compact = false
}: OwnProps) {
  const { t }: { t: any } = useTranslation();
  const baseSx = compact ? compactTextFieldSx : { m: 0 };
  const rootSx = compact
    ? {
        minWidth: 180,
        ...compactTextFieldSx
      }
    : baseSx;
  return (
    <TextField
      fullWidth={fullWidth}
      size={compact ? 'small' : undefined}
      sx={{ m: 0, ...rootSx }}
      InputProps={{
        startAdornment: (
          <InputAdornment position="start">
            <SearchTwoToneIcon
              color="primary"
              fontSize={compact ? 'small' : 'medium'}
            />
          </InputAdornment>
        )
      }}
      placeholder={t('search')}
      variant="outlined"
      onChange={onChange}
    />
  );
}
