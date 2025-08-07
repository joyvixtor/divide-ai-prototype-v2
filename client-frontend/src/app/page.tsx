'use client';

import { ThemeProvider } from '@mui/material/styles';
import CssBaseline from '@mui/material/CssBaseline';
import { theme } from './theme';
import ClientApp from './components/ClientApp';

export default function Home() {
  return (
    <ThemeProvider theme={theme}>
      <CssBaseline />
      <ClientApp />
    </ThemeProvider>
  );
}
