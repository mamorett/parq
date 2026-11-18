import { useEffect, useState } from 'react';
import { Navbar, NavbarGroup, Alignment, Button, Classes, NonIdealState, Spinner, MenuItem, OverlayToaster, type Toaster, Intent, Dialog, H5, Text, ControlGroup, InputGroup, Tag, Tooltip, HTMLSelect } from '@blueprintjs/core';
import { Select } from '@blueprintjs/select';
import { useQueryClient } from '@tanstack/react-query';
import { useSchema, useParquets } from './hooks/useSchema';
import { useUrlState, countActiveFilters } from './hooks/useUrlState';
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
  const [isAdvancedOpen, setIsAdvancedOpen] = useState(false);
  const [localQ, setLocalQ] = useState(state.q || '');
  const [prevStateQ, setPrevStateQ] = useState(state.q || '');
  if ((state.q || '') !== prevStateQ) {
    setPrevStateQ(state.q || '');
    setLocalQ(state.q || '');
  }
  const [theme, setTheme] = useState<'editorial' | 'dark-nord'>(() => {
    return (localStorage.getItem('parq-theme') as 'editorial' | 'dark-nord') || 'editorial';
  });

  useEffect(() => {
    const handler = setTimeout(() => {
      if ((state.q || '') !== localQ) {
        updateState({ q: localQ, page: 1 });
      }
    }, 250);
    return () => clearTimeout(handler);
  }, [localQ, state.q, updateState]);

  useEffect(() => {
    if (theme === 'dark-nord') {
      document.body.classList.add('theme-dark-nord', 'bp6-dark');
    } else {
      document.body.classList.remove('theme-dark-nord', 'bp6-dark');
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

  const activeFilters = countActiveFilters(state);

  const sortColumns = (schema?.columns || [])
    .filter((c) => c.sortable)
    .map((c) => ({ name: c.name, label: c.label }));
  const currentSort = state.sort || schema?.default_sort.column || (sortColumns.length > 0 ? sortColumns[0].name : '');
  const currentOrder = state.order || schema?.default_sort.order || 'asc';
  const currentSize = state.size || schema?.pagination.default_page_size || 10;
  const pageSizeOptions = schema?.pagination.page_size_options || [10, 20, 50, 100];

  return (
    <div className={theme === 'dark-nord' ? 'theme-dark-nord' : 'theme-editorial'}>
      <Navbar className={theme === 'dark-nord' ? 'theme-dark-nord' : 'theme-editorial'}>
        <NavbarGroup align={Alignment.LEFT} style={{ gap: '0.5rem', flexWrap: 'wrap' }}>
          <Navbar.Heading style={{ fontWeight: 'bold', color: 'var(--accent-primary)', display: 'flex', alignItems: 'center', gap: '0.45rem' }}>
            <img src={logoUrl} alt="Parq" style={{ height: '28px', width: '28px', objectFit: 'contain' }} />
            <span>Parq</span>
          </Navbar.Heading>
          <Navbar.Divider />
          {parquets && parquets.length > 1 && (
            <>
              {parquetSelect}
              <Navbar.Divider />
            </>
          )}
          <ControlGroup style={{ alignItems: 'center' }}>
            <Tooltip
              content={
                <div style={{ maxWidth: '320px' }}>
                  <div><strong>Operators &amp; Inline Modifiers:</strong></div>
                  <div><code>word1 word2</code> — AND (both match)</div>
                  <div><code>word1 OR word2</code> — OR (either matches)</div>
                  <div><code>"exact phrase"</code> — Exact phrase match</div>
                  <div><code>-exclude</code> — NOT (exclude term)</div>
                  <div><code>(group)</code> — Parentheses for grouping</div>
                  <div><code>col:value</code> — Filter specific column</div>
                  <div><code>name:foo</code> / <code>path:bar</code> / <code>subdir:2026</code></div>
                  <div><code>ext:png,jpg</code> / <code>aspect:16:9</code> / <code>has:image</code></div>
                </div>
              }
              hoverOpenDelay={400}
              position="bottom"
            >
              <InputGroup
                leftIcon="search"
                placeholder="Search rows (col:val, ext:png, -exclude)..."
                small
                value={localQ}
                onChange={(e) => setLocalQ(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') {
                    updateState({ q: localQ, page: 1 });
                    (e.target as HTMLElement).blur();
                  } else if (e.key === 'Escape') {
                    (e.target as HTMLElement).blur();
                  }
                }}
                rightElement={
                  localQ ? (
                    <Button
                      icon="cross"
                      minimal
                      small
                      onClick={() => {
                        setLocalQ('');
                        updateState({ q: '', page: 1 });
                      }}
                    />
                  ) : undefined
                }
                style={{ width: '240px' }}
              />
            </Tooltip>
            <Tooltip content="Open advanced search & filters panel">
              <Button
                className={Classes.MINIMAL}
                small
                icon="filter-list"
                active={isAdvancedOpen || activeFilters > 0}
                onClick={() => setIsAdvancedOpen((prev) => !prev)}
                text="Filters"
                rightIcon={
                  activeFilters > 0 ? (
                    <Tag
                      round
                      minimal
                      intent={Intent.PRIMARY}
                      style={{ fontSize: '0.65rem', height: '16px', lineHeight: '16px', minWidth: '16px', padding: '0 4px' }}
                    >
                      {activeFilters}
                    </Tag>
                  ) : undefined
                }
              />
            </Tooltip>
          </ControlGroup>

          <Navbar.Divider />

          {/* Sort By & Order */}
          {sortColumns.length > 0 && (
            <div style={{ display: 'flex', alignItems: 'center', gap: '0.3rem' }}>
              <span style={{ fontSize: '0.75rem', color: 'var(--text-muted)', fontFamily: 'var(--font-mono)' }}>Sort:</span>
              <HTMLSelect
                minimal
                value={currentSort}
                onChange={(e) => {
                  updateState({ sort: e.target.value, page: 1 });
                  e.currentTarget.blur();
                }}
                options={sortColumns.map((c) => ({ label: c.label, value: c.name }))}
              />
              <HTMLSelect
                minimal
                value={currentOrder}
                onChange={(e) => {
                  updateState({ order: e.target.value as 'asc' | 'desc', page: 1 });
                  e.currentTarget.blur();
                }}
                options={[
                  { label: 'Asc ↗', value: 'asc' },
                  { label: 'Desc ↘', value: 'desc' },
                ]}
              />
            </div>
          )}

          {/* Page Size */}
          <div style={{ display: 'flex', alignItems: 'center', gap: '0.3rem' }}>
            <span style={{ fontSize: '0.75rem', color: 'var(--text-muted)', fontFamily: 'var(--font-mono)' }}>Size:</span>
            <HTMLSelect
              minimal
              value={currentSize}
              onChange={(e) => {
                updateState({ size: Number(e.target.value), page: 1 });
                e.currentTarget.blur();
              }}
              options={pageSizeOptions.map((n) => ({ label: String(n), value: n }))}
            />
          </div>
        </NavbarGroup>

        <NavbarGroup align={Alignment.RIGHT} style={{ gap: '0.25rem' }}>
          <Button className={Classes.MINIMAL} small icon="info-sign" text="Stats" onClick={() => updateState({ showStats: true })} />
          <Button className={Classes.MINIMAL} small icon="refresh" title="Refresh" onClick={handleRefresh} />
          <Button className={Classes.MINIMAL} small icon="help" title="About Parq" onClick={() => setIsAboutOpen(true)} />
          <Button
            className={Classes.MINIMAL}
            small
            icon={theme === 'dark-nord' ? 'flash' : 'moon'}
            title={theme === 'dark-nord' ? 'Switch to Light Theme' : 'Switch to Dark Theme'}
            onClick={() => setTheme(theme === 'dark-nord' ? 'editorial' : 'dark-nord')}
          />
        </NavbarGroup>
      </Navbar>
      <Layout
        schema={schema!}
        parquetName={activeParquet}
        isAdvancedOpen={isAdvancedOpen}
        onToggleAdvanced={() => setIsAdvancedOpen((prev) => !prev)}
      />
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
