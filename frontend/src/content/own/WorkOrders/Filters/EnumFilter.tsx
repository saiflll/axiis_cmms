import * as React from 'react';
import { ReactNode } from 'react';
import { enumerate } from '../../../../utils/displayers';
import {
  Button,
  Checkbox,
  FormControlLabel,
  Menu,
  MenuItem
} from '@mui/material';
import { useTranslation } from 'react-i18next';
import { FilterField } from '../../../../models/owns/page';
import { pushOrRemove } from '../../../../utils/overall';
import { compactButtonSx } from 'src/theme/compactControls';

interface OwnProps {
  filterFields: FilterField[];
  onChange: (filterFields: FilterField[]) => void;
  completeOptions: string[];
  fieldName: string;
  icon: ReactNode;
  /** Gaya ringkas (34px) untuk baris filter di header folder tab. */
  compact?: boolean;
}
function EnumFilter({
  filterFields,
  onChange,
  completeOptions,
  fieldName,
  icon,
  compact = false
}: OwnProps) {
  const [anchorEl, setAnchorEl] = React.useState<null | HTMLElement>(null);
  const openMenu = Boolean(anchorEl);
  const { t }: { t: any } = useTranslation();

  const handleOpenMenu = (event: React.MouseEvent<HTMLButtonElement>) => {
    setAnchorEl(event.currentTarget);
  };
  const handleCloseMenu = () => {
    setAnchorEl(null);
  };
  return (
    <>
      <Button
        onClick={handleOpenMenu}
        size={compact ? 'small' : undefined}
        sx={{
          '& .MuiButton-startIcon': { margin: '0px' },
          minWidth: 0,
          ...(compact && compactButtonSx)
        }}
        variant={'outlined'}
        startIcon={icon}
      >
        {enumerate(
          filterFields
            .find(({ field }) => field === fieldName)
            .values.map((priority) => t(priority))
        )}
      </Button>
      <Menu
        id="basic-menu"
        anchorEl={anchorEl}
        open={openMenu}
        onClose={handleCloseMenu}
        MenuListProps={{
          'aria-labelledby': 'basic-button'
        }}
      >
        {completeOptions.map((option, index) => {
          const isChecked = filterFields.some(
            (filterField) =>
              filterField.field === fieldName &&
              filterField.values.includes(option)
          );
          const handleChange = () => {
            const newFilterFields = [...filterFields];
            const filterFieldIndex = newFilterFields.findIndex(
              (filterField) => filterField.field === fieldName
            );
            newFilterFields[filterFieldIndex] = {
              ...newFilterFields[filterFieldIndex],
              values: pushOrRemove(
                newFilterFields[filterFieldIndex].values,
                !isChecked,
                option
              )
            };
            onChange(newFilterFields);
          };
          return (
            <MenuItem key={index} onClick={handleChange}>
              <FormControlLabel
                control={<Checkbox checked={isChecked} />}
                label={t(option)}
                onClick={(e) => e.preventDefault()}
              />
            </MenuItem>
          );
        })}
      </Menu>
    </>
  );
}
export default EnumFilter;
