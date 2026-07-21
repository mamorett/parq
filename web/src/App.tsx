import { useEffect, useState } from 'react';
import { Navbar, NavbarGroup, Alignment, Button, Classes, NonIdealState, Spinner, MenuItem, OverlayToaster, type Toaster, Intent, Dialog, H5, Text } from '@blueprintjs/core';
import { Select } from '@blueprintjs/select';
import { useQueryClient } from '@tanstack/react-query';
import { useSchema, useParquets } from './hooks/useSchema';
import { useUrlState } from './hooks/useUrlState';
import { Layout } from './components/Layout';
import { StatsDrawer } from './components/StatsDrawer';
import logoUrl from './assets/logo.png';

let toasterRef: Toaster | null = null;
export function showToaster(toast: Parameters<Toaster['show']>[0]) {
  toasterRef?.show(toast);
}

function App() {
  const { data: parquets, isLoading: loadingParquets, refetch } = useParquets();
  const queryClient = useQueryClient();
  const [activeParquet, setActiveParquet] = useState<string>('');
  const { data: schema, isLoading, error } = useSchema(activeParquet || undefined);
  const { state, updateState } = useUrlState();
  const [isAboutOpen, setIsAboutOpen] = useState(false);
  const [theme, setTheme] = useState<'editorial' | 'dark-nord'>(() => {
    return (localStorage.getItem('parq-theme') as 'editorial' | 'dark-nord') || 'editorial';
  });

  useEffect(() => {
    if (theme === 'dark-nord') {
      document.body.classList.add('theme-dark-nord');
    } else {
      document.body.classList.remove('theme-dark-nord');
    }
    localStorage.setItem('parq-theme', theme);
  }, [theme]);


  const handleRefresh = () => {
    queryClient.invalidateQueries({ queryKey: ['parquets'] });
    refetch();
    showToaster({ message: 'Parquet list refreshed', intent: Intent.SUCCESS, icon: 'refresh' });
  };

  // Initialize active parquet from URL or first available
  useEffect(() => {
    const urlParquet = new URLSearchParams(window.location.search).get('parquet');
    if (urlParquet) {
      setActiveParquet(urlParquet);
    } else if (parquets && parquets.length > 0) {
      setActiveParquet(parquets[0]);
    }
  }, [parquets]);

  // Update URL when parquet changes
  useEffect(() => {
    if (activeParquet) {
      const url = new URL(window.location.href);
      url.searchParams.set('parquet', activeParquet);
      window.history.replaceState({}, '', url.toString());
    }
  }, [activeParquet]);

  useEffect(() => {
    if (schema && state.size === 0) {
      updateState({ size: schema.pagination.default_page_size });
    }
  }, [schema, state.size, updateState]);

  if (isLoading || loadingParquets) {
    return (
      <div style={{ display: 'flex', height: '100vh', alignItems: 'center', justifyContent: 'center' }}>
        <Spinner size={50} />
      </div>
    );
  }

  if (error) {
    return (
      <NonIdealState
        icon="error"
        title="Failed to load schema"
        description={(error as Error).message}
        action={<Button icon="refresh" onClick={() => window.location.reload()}>Retry</Button>}
      />
    );
  }

  const parquetSelect = (
    <Select<string>
      items={parquets || []}
      itemRenderer={(item, { handleClick, modifiers }) => {
        if (!modifiers.matchesPredicate) return null;
        return <MenuItem key={item} text={item} active={item === activeParquet} onClick={handleClick} />;
      }}
      onItemSelect={(item) => setActiveParquet(item)}
      popoverProps={{ minimal: true }}
    >
      <Button minimal small text={activeParquet || 'Select file'} icon="database" />
    </Select>
  );

  return (
    <div className={theme === 'dark-nord' ? 'theme-dark-nord' : 'theme-editorial'}>
      <Navbar className={theme === 'dark-nord' ? 'theme-dark-nord' : 'theme-editorial'}>
        <NavbarGroup align={Alignment.LEFT}>
          <Navbar.Heading style={{ fontWeight: 'bold', color: 'var(--accent-primary)' }}>Parq</Navbar.Heading>
          <Navbar.Divider />
          {parquets && parquets.length > 1 && (
            <>
              {parquetSelect}
              <Navbar.Divider />
            </>
          )}
          <Button className={Classes.MINIMAL} icon="home" text="Explorer" />
          <Button className={Classes.MINIMAL} icon="info-sign" text="Stats" onClick={() => updateState({ showStats: true })} />
          <Button className={Classes.MINIMAL} icon="refresh" text="Refresh" onClick={handleRefresh} />
          <Button className={Classes.MINIMAL} icon="help" text="About" onClick={() => setIsAboutOpen(true)} />
          <Button 
            className={Classes.MINIMAL} 
            icon={theme === 'dark-nord' ? 'flash' : 'moon'} 
            text={theme === 'dark-nord' ? 'Light Theme' : 'Dark Theme'} 
            onClick={() => setTheme(theme === 'dark-nord' ? 'editorial' : 'dark-nord')} 
          />
        </NavbarGroup>
      </Navbar>
      <Layout schema={schema!} parquetName={activeParquet} />
      <StatsDrawer isOpen={state.showStats} onClose={() => updateState({ showStats: false })} parquetName={activeParquet} />
      <Dialog
        isOpen={isAboutOpen}
        onClose={() => setIsAboutOpen(false)}
        title="About Parq"
        icon="help"
        style={{ width: '90%', maxWidth: '500px' }}
      >
        <div className={Classes.DIALOG_BODY} style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', textAlign: 'center', padding: '1.5rem', gap: '1rem' }}>
          <img src={logoUrl} alt="Parq Logo" style={{ width: '180px', height: '180px', objectFit: 'contain', marginBottom: '0.5rem' }} />
          <H5 style={{ margin: 0, fontWeight: 'bold', color: 'var(--accent-primary)', textTransform: 'uppercase', letterSpacing: '0.1em' }}>Parq Explorer & Editor</H5>
          <Text style={{ fontFamily: 'var(--font-mono)', fontSize: '0.85rem', color: 'var(--text-secondary)' }}>Version 1.0.0</Text>
          
          <div style={{ margin: '0.5rem 0', display: 'flex', flexDirection: 'column', gap: '0.25rem' }}>
            <Text style={{ fontSize: '0.9rem', color: 'var(--text-primary)' }}>
              An extensible, high-performance explorer and editor for Parquet datasets.
            </Text>
          </div>

          <div style={{ borderTop: '1px solid var(--border-light)', width: '100%', paddingTop: '1rem', display: 'flex', flexDirection: 'column', gap: '0.25rem', fontFamily: 'var(--font-mono)', fontSize: '0.75rem' }}>
            <Text style={{ color: 'var(--text-muted)' }}>Copyright © 2026 Mattia Moretti</Text>
            <Text style={{ color: 'var(--text-muted)' }}>Built with Go • React • BlueprintJS • TypeScript</Text>
            <Text style={{ color: 'var(--text-muted)' }}>Licensed under the MIT License</Text>
          </div>
        </div>
      </Dialog>
      <OverlayToaster ref={(ref) => { toasterRef = ref; }} position="top-right" />
    </div>
  );
}

export default App;
