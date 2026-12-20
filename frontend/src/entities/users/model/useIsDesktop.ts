import { createContext, useContext } from 'react';

export const DesktopContext = createContext(false);

export const useIsDesktop = () => useContext(DesktopContext);
