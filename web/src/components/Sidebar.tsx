import { useState } from 'react';
import { H6, InputGroup, Icon, Tag, Button, Spinner } from '@blueprintjs/core';
import { useQuery } from '@tanstack/react-query';
import type { Config } from '../types';
import { useUrlState } from '../hooks/useUrlState';
import { fetchSubdirs } from '../api';

interface SidebarProps {
  schema: Config;
  parquetName?: string;
}

export function Sidebar({ schema, parquetName }: SidebarProps) {
  const { state, updateState } = useUrlState();
  const [subdirFilter, setSubdirFilter] = useState('');

  const pathCol = schema.columns.find((c) => c.type === 'path');
  const { data: subdirs, isLoading } = useQuery({
    queryKey: ['subdirs', parquetName || 'default', pathCol?.name],
    queryFn: () => fetchSubdirs(pathCol!.name, parquetName),
    enabled: Boolean(pathCol),
    staleTime: 60000,
  });

  const filteredSubdirs = (subdirs || []).filter((d) => {
    if (!subdirFilter.trim()) return true;
    return d.toLowerCase().includes(subdirFilter.toLowerCase());
  });

  const activeSubdir = (state.subdirs && state.subdirs.length > 0) ? state.subdirs[0] : '';

  const selectSubdir = (sub: string) => {
    if (!sub || activeSubdir === sub) {
      updateState({ subdirs: [], page: 1 });
    } else {
      updateState({ subdirs: [sub], page: 1 });
    }
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', minHeight: 0 }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: '0.75rem' }}>
        <H6 style={{ margin: 0, color: 'var(--accent-primary)' }}>Subfolders</H6>
        {subdirs && <Tag minimal style={{ fontSize: '0.7rem' }}>{subdirs.length}</Tag>}
      </div>

      <InputGroup
        leftIcon="filter"
        placeholder="Filter folders..."
        small
        value={subdirFilter}
        onChange={(e) => setSubdirFilter(e.target.value)}
        rightElement={
          subdirFilter ? (
            <Button minimal small icon="cross" onClick={() => setSubdirFilter('')} />
          ) : undefined
        }
        style={{ marginBottom: '0.75rem' }}
      />

      <div className="subdir-list">
        {!isLoading && (
          <div
            className={`subdir-item ${activeSubdir === '' ? 'active' : ''}`}
            onClick={() => selectSubdir('')}
            title="All folders"
          >
            <Icon
              icon={activeSubdir === '' ? 'folder-open' : 'folder-close'}
              size={14}
              style={{
                marginRight: '6px',
                flexShrink: 0,
                color: activeSubdir === '' ? 'var(--accent-primary)' : 'var(--text-muted)',
              }}
            />
            <span>All Folders</span>
          </div>
        )}

        {isLoading && (
          <div style={{ padding: '1rem', textAlign: 'center' }}>
            <Spinner size={22} />
          </div>
        )}

        {!isLoading && filteredSubdirs.length === 0 && (
          <div style={{ padding: '0.5rem', color: 'var(--text-muted)', fontSize: '0.8rem', fontFamily: 'var(--font-mono)' }}>
            No subfolders found.
          </div>
        )}

        {!isLoading &&
          filteredSubdirs.map((sub) => {
            const isActive = activeSubdir === sub;
            return (
              <div
                key={sub}
                className={`subdir-item ${isActive ? 'active' : ''}`}
                onClick={() => selectSubdir(sub)}
                title={sub}
              >
                <Icon
                  icon={isActive ? 'folder-open' : 'folder-close'}
                  size={14}
                  style={{
                    marginRight: '6px',
                    flexShrink: 0,
                    color: isActive ? 'var(--accent-primary)' : 'var(--text-muted)',
                  }}
                />
                <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{sub}</span>
              </div>
            );
          })}
      </div>
    </div>
  );
}
