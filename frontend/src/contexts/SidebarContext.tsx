import { FC, useState, createContext, useEffect } from 'react';

type SidebarContext = {
  sidebarToggle: boolean;
  toggleSidebar: () => void;
  closeSidebar: () => void;
  miniSidebar: boolean;
  toggleMiniSidebar: () => void;
};

// eslint-disable-next-line @typescript-eslint/no-redeclare
export const SidebarContext = createContext<SidebarContext>(
  {} as SidebarContext
);

export const SidebarProvider: FC = ({ children }) => {
  const [sidebarToggle, setSidebarToggle] = useState(false);
  const [miniSidebar, setMiniSidebar] = useState<boolean>(() => {
    return localStorage.getItem('axiis_mini_sidebar') === 'true';
  });

  const toggleSidebar = () => {
    setSidebarToggle(!sidebarToggle);
  };
  const closeSidebar = () => {
    setSidebarToggle(false);
  };
  const toggleMiniSidebar = () => {
    setMiniSidebar((prev) => {
      const next = !prev;
      localStorage.setItem('axiis_mini_sidebar', String(next));
      return next;
    });
  };

  return (
    <SidebarContext.Provider
      value={{
        sidebarToggle,
        toggleSidebar,
        closeSidebar,
        miniSidebar,
        toggleMiniSidebar
      }}
    >
      {children}
    </SidebarContext.Provider>
  );
};
