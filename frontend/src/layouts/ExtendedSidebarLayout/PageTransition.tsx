import { FC, ReactNode, useEffect, useState } from 'react';
import { useLocation } from 'react-router-dom';
import { Box } from '@mui/material';

// PageTransition: transisi halus (fade + slide ringan) setiap navigasi halaman.
// Profesional dan tidak berlebihan — 220ms ease-out.
interface Props {
  children: ReactNode;
}

const PageTransition: FC<Props> = ({ children }) => {
  const { pathname } = useLocation();
  const [visible, setVisible] = useState(false);

  useEffect(() => {
    setVisible(false);
    const t = requestAnimationFrame(() =>
      requestAnimationFrame(() => setVisible(true))
    );
    return () => cancelAnimationFrame(t);
  }, [pathname]);

  return (
    <Box
      sx={{
        opacity: visible ? 1 : 0,
        transform: visible ? 'translateY(0)' : 'translateY(10px)',
        transition: 'opacity 220ms ease-out, transform 220ms ease-out',
        willChange: 'opacity, transform'
      }}
    >
      {children}
    </Box>
  );
};

export default PageTransition;
