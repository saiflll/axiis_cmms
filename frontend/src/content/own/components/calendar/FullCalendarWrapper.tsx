import { styled, Box } from '@mui/material';

export const FullCalendarWrapper = styled(Box)(
  ({ theme }) => `
    position: relative;
    width: 100%;
   
    & .fc-license-message {
      display: none;
    }
    .fc {
      height: 73vh !important;

      .fc-daygrid-day, .fc-timegrid-slot {
        cursor: pointer;
      }
      .fc-col-header-cell {
        padding: ${theme.spacing(1)};
        background: ${theme.colors.alpha.black[5]};
      }

      .fc-scrollgrid {
        border: 2px solid ${theme.colors.alpha.black[10]};
        border-right-width: 1px;
        border-bottom-width: 1px;
      }

      .fc-cell-shaded,
      .fc-list-day-cushion {
        background: ${theme.colors.alpha.black[5]};
      }

      .fc-list-event-graphic {
        padding-right: ${theme.spacing(1)};
      }

      .fc-theme-standard td, .fc-theme-standard th,
      .fc-col-header-cell {
        border: 1px solid ${theme.colors.alpha.black[10]};
      }

      .fc-event {
        padding: 1px 3px;
        line-height: 16px !important;
        overflow: hidden;
      }

      .fc-daygrid-event {
        white-space: nowrap !important;
        overflow: hidden !important;
      }

      .fc-list-day-side-text {
        font-weight: normal;
        color: ${theme.colors.alpha.black[70]};
      }

      .fc-list-event:hover td,
      td.fc-daygrid-day.fc-day-today {
        background-color: ${theme.colors.primary.lighter};
      }

      td.fc-daygrid-day:hover,
      .fc-highlight {
        background: ${theme.colors.alpha.black[10]};
      }
    }
  `
);
