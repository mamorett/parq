import React from 'react';
import {
  Collapse,
  Button,
  InputGroup,
  HTMLSelect,
  Switch,
  Tag,
  CompoundTag,
  Intent,
  Classes,
} from '@blueprintjs/core';
import type { Config } from '../types';
import { type UrlState, countActiveFilters, clearSearchFilters } from '../hooks/useUrlState';

interface AdvancedSearchPanelProps {
  schema: Config;
  state: UrlState;
  updateState: (updates: Partial<UrlState>) => void;
  isOpen: boolean;
  onToggle: () => void;
  totalResults?: number;
}

const EXT_OPTIONS = ['png', 'jpg', 'webp', 'gif', 'bmp', 'mp4'];

export const AdvancedSearchPanel: React.FC<AdvancedSearchPanelProps> = ({
  schema,
  state,
  updateState,
  isOpen,
  onToggle,
  totalResults,
}) => {
  const activeCount = countActiveFilters(state);
  const hasActiveFilters = activeCount > 0 || Boolean(state.q);
  const hasPathCol = schema.columns.some((c) => c.type === 'path');

  const searchableCols = schema.columns.filter((c) => c.searchable);
  const textFilterCols = searchableCols.filter((c) => c.type !== 'path').slice(0, 4);

  const selectedExts = (state.ext || '')
    .split(',')
    .map((e) => e.trim().toLowerCase().replace('.', ''))
    .filter(Boolean);

  const toggleExt = (ext: string) => {
    const newExts = selectedExts.includes(ext)
      ? selectedExts.filter((e) => e !== ext)
      : [...selectedExts, ext];
    updateState({ ext: newExts.join(','), page: 1 });
  };

  const allSearchableNames = searchableCols.map((c) => c.name);
  const isAllFields = !state.fields || state.fields === 'all';
  const currentFields = isAllFields
    ? allSearchableNames
    : state.fields!
        .split(',')
        .map((f) => f.trim())
        .filter(Boolean);

  const toggleField = (colName: string) => {
    let fields = [...currentFields];
    if (fields.includes(colName)) {
      fields = fields.filter((f) => f !== colName);
    } else {
      fields.push(colName);
    }
    if (fields.length === 0 || fields.length === allSearchableNames.length) {
      updateState({ fields: undefined, page: 1 });
    } else {
      updateState({ fields: fields.join(','), page: 1 });
    }
  };

  const updateColFilter = (colName: string, val: string) => {
    const next = { ...(state.colFilters || {}) };
    if (val) {
      next[colName] = val;
    } else {
      delete next[colName];
    }
    updateState({
      colFilters: Object.keys(next).length > 0 ? next : undefined,
      page: 1,
    });
  };

  const getSizePreset = () => {
    if (state.minSize === 10485760) return 'gt10mb';
    if (state.minSize === 52428800) return 'gt50mb';
    if (state.maxSize === 1048576) return 'lt1mb';
    if (state.minSize === 1048576 && state.maxSize === 10485760) return '1to10mb';
    return '';
  };

  const handleSizePresetChange = (val: string) => {
    switch (val) {
      case 'lt1mb':
        updateState({ minSize: undefined, maxSize: 1048576, page: 1 });
        break;
      case '1to10mb':
        updateState({ minSize: 1048576, maxSize: 10485760, page: 1 });
        break;
      case 'gt10mb':
        updateState({ minSize: 10485760, maxSize: undefined, page: 1 });
        break;
      case 'gt50mb':
        updateState({ minSize: 52428800, maxSize: undefined, page: 1 });
        break;
      default:
        updateState({ minSize: undefined, maxSize: undefined, page: 1 });
        break;
    }
  };

  return (
    <div className="advanced-search-wrapper">
      {/* Active Filter Chips Bar */}
      {hasActiveFilters && (
        <div className="filter-chips-bar">
          <div style={{ display: 'flex', alignItems: 'center', gap: '0.4rem', flexWrap: 'wrap', flex: 1 }}>
            {totalResults !== undefined && (
              <Tag minimal intent="primary" style={{ fontFamily: 'var(--font-mono)', fontSize: '0.75rem' }}>
                {totalResults} {totalResults === 1 ? 'result' : 'results'}
              </Tag>
            )}

            {state.q && (
              <CompoundTag
                leftContent="Search"
                intent={Intent.PRIMARY}
                onRemove={() => updateState({ q: '', page: 1 })}
                style={{ fontSize: '0.75rem' }}
              >
                {state.q}
              </CompoundTag>
            )}

            {state.fields && state.fields !== 'all' && (
              <CompoundTag
                leftContent="Scope"
                intent={Intent.NONE}
                onRemove={() => updateState({ fields: undefined, page: 1 })}
                style={{ fontSize: '0.75rem' }}
              >
                {state.fields}
              </CompoundTag>
            )}

            {state.prompt && (
              <CompoundTag
                leftContent="Prompt"
                intent={Intent.SUCCESS}
                onRemove={() => updateState({ prompt: undefined, page: 1 })}
                style={{ fontSize: '0.75rem' }}
              >
                {state.prompt}
              </CompoundTag>
            )}

            {state.meta && (
              <CompoundTag
                leftContent="Metadata"
                intent={Intent.WARNING}
                onRemove={() => updateState({ meta: undefined, page: 1 })}
                style={{ fontSize: '0.75rem' }}
              >
                {state.meta}
              </CompoundTag>
            )}

            {state.colFilters &&
              Object.entries(state.colFilters).map(([colName, val]) => {
                if (!val) return null;
                const colDef = schema.columns.find((c) => c.name === colName);
                return (
                  <CompoundTag
                    key={colName}
                    leftContent={colDef ? colDef.label : colName}
                    intent={Intent.SUCCESS}
                    onRemove={() => updateColFilter(colName, '')}
                    style={{ fontSize: '0.75rem' }}
                  >
                    {val}
                  </CompoundTag>
                );
              })}

            {state.name && (
              <CompoundTag
                leftContent="Name"
                intent={Intent.NONE}
                onRemove={() => updateState({ name: undefined, page: 1 })}
                style={{ fontSize: '0.75rem' }}
              >
                {state.name}
              </CompoundTag>
            )}

            {state.pathFilter && (
              <CompoundTag
                leftContent="Path"
                intent={Intent.NONE}
                onRemove={() => updateState({ pathFilter: undefined, page: 1 })}
                style={{ fontSize: '0.75rem' }}
              >
                {state.pathFilter}
              </CompoundTag>
            )}

            {state.subdirs &&
              state.subdirs.map((sub) => (
                <CompoundTag
                  key={sub}
                  leftContent="Subfolder"
                  intent={Intent.NONE}
                  onRemove={() =>
                    updateState({
                      subdirs: (state.subdirs || []).filter((s) => s !== sub),
                      page: 1,
                    })
                  }
                  style={{ fontSize: '0.75rem' }}
                >
                  {sub}
                </CompoundTag>
              ))}

            {state.ext && (
              <CompoundTag
                leftContent="Type"
                intent={Intent.NONE}
                onRemove={() => updateState({ ext: undefined, page: 1 })}
                style={{ fontSize: '0.75rem' }}
              >
                {state.ext.toUpperCase()}
              </CompoundTag>
            )}

            {state.aspect && (
              <CompoundTag
                leftContent="Aspect"
                intent={Intent.NONE}
                onRemove={() => updateState({ aspect: undefined, page: 1 })}
                style={{ fontSize: '0.75rem' }}
              >
                {state.aspect}
              </CompoundTag>
            )}

            {state.hasImage !== undefined && (
              <CompoundTag
                leftContent="Has Image"
                intent={Intent.NONE}
                onRemove={() => updateState({ hasImage: undefined, page: 1 })}
                style={{ fontSize: '0.75rem' }}
              >
                {state.hasImage ? 'Yes' : 'No'}
              </CompoundTag>
            )}

            {(state.minSize || state.maxSize) && (
              <CompoundTag
                leftContent="Size"
                intent={Intent.NONE}
                onRemove={() => updateState({ minSize: undefined, maxSize: undefined, page: 1 })}
                style={{ fontSize: '0.75rem' }}
              >
                {state.minSize ? `>${Math.round(state.minSize / 1048576)}MB ` : ''}
                {state.maxSize ? `<${Math.round(state.maxSize / 1048576)}MB` : ''}
              </CompoundTag>
            )}

            {(state.fromDate || state.toDate) && (
              <CompoundTag
                leftContent="Date"
                intent={Intent.NONE}
                onRemove={() => updateState({ fromDate: undefined, toDate: undefined, page: 1 })}
                style={{ fontSize: '0.75rem' }}
              >
                {state.fromDate || '...'} to {state.toDate || '...'}
              </CompoundTag>
            )}
          </div>

          <Button
            minimal
            small
            icon="reset"
            text="Clear all"
            onClick={() => clearSearchFilters(updateState)}
            style={{ fontFamily: 'var(--font-mono)', fontSize: '0.75rem' }}
          />
        </div>
      )}

      {/* Collapsible Advanced Form */}
      <Collapse isOpen={isOpen}>
        <div className="advanced-search-panel">
          <div className="advanced-search-grid">
            {/* Dynamic Searchable Text Column Filters */}
            {textFilterCols.map((col) => (
              <div key={col.name} style={{ minWidth: 0 }}>
                <label className="field-label">{col.label} Contains</label>
                <InputGroup
                  leftIcon={col.name.toLowerCase().includes('prompt') ? 'lightbulb' : 'search-template'}
                  placeholder={`Filter ${col.label}...`}
                  small
                  value={state.colFilters?.[col.name] || ''}
                  onChange={(e) => updateColFilter(col.name, e.target.value)}
                />
              </div>
            ))}

            {/* Path & Filename Filters */}
            {hasPathCol && (
              <>
                <div style={{ minWidth: 0 }}>
                  <label className="field-label">Subfolder / Path Filter</label>
                  <InputGroup
                    leftIcon="folder-open"
                    placeholder="e.g. outputs/2026..."
                    small
                    value={state.pathFilter || ''}
                    onChange={(e) => updateState({ pathFilter: e.target.value || undefined, page: 1 })}
                  />
                </div>

                <div style={{ minWidth: 0 }}>
                  <label className="field-label">Filename Filter</label>
                  <InputGroup
                    leftIcon="document"
                    placeholder="e.g. image_0001..."
                    small
                    value={state.name || ''}
                    onChange={(e) => updateState({ name: e.target.value || undefined, page: 1 })}
                  />
                </div>

                <div style={{ minWidth: 0 }}>
                  <label className="field-label">Aspect Ratio</label>
                  <HTMLSelect
                    fill
                    minimal
                    value={state.aspect || ''}
                    onChange={(e) => updateState({ aspect: e.target.value || undefined, page: 1 })}
                    options={[
                      { label: 'Any Aspect Ratio', value: '' },
                      { label: 'Square (1:1)', value: 'square' },
                      { label: 'Portrait (Height > Width)', value: 'portrait' },
                      { label: 'Landscape (Width > Height)', value: 'landscape' },
                      { label: '16:9 Widescreen', value: '16:9' },
                      { label: '9:16 Vertical', value: '9:16' },
                      { label: '4:3 Standard', value: '4:3' },
                      { label: '3:2 Classic Photo', value: '3:2' },
                    ]}
                  />
                </div>

                <div style={{ minWidth: 0 }}>
                  <label className="field-label">File Size</label>
                  <HTMLSelect
                    fill
                    minimal
                    value={getSizePreset()}
                    onChange={(e) => handleSizePresetChange(e.target.value)}
                    options={[
                      { label: 'Any Size', value: '' },
                      { label: 'Small (< 1 MB)', value: 'lt1mb' },
                      { label: 'Medium (1 MB – 10 MB)', value: '1to10mb' },
                      { label: 'Large (> 10 MB)', value: 'gt10mb' },
                      { label: 'Huge (> 50 MB)', value: 'gt50mb' },
                    ]}
                  />
                </div>
              </>
            )}

            {/* Date Range */}
            <div style={{ minWidth: 0 }}>
              <label className="field-label">Date Range</label>
              <div style={{ display: 'flex', gap: '0.35rem', alignItems: 'center', flexWrap: 'wrap' }}>
                <input
                  type="date"
                  className="bp6-input bp6-small"
                  style={{ flex: '1 1 115px', minWidth: 0, fontFamily: 'var(--font-mono)', fontSize: '0.72rem' }}
                  value={state.fromDate || ''}
                  onChange={(e) => updateState({ fromDate: e.target.value || undefined, page: 1 })}
                />
                <input
                  type="date"
                  className="bp6-input bp6-small"
                  style={{ flex: '1 1 115px', minWidth: 0, fontFamily: 'var(--font-mono)', fontSize: '0.72rem' }}
                  value={state.toDate || ''}
                  onChange={(e) => updateState({ toDate: e.target.value || undefined, page: 1 })}
                />
              </div>
            </div>

            {/* Switches */}
            {hasPathCol && (
              <div style={{ minWidth: 0 }}>
                <label className="field-label">Image File</label>
                <div style={{ display: 'flex', alignItems: 'center', minHeight: '24px' }}>
                  <Switch
                    className={Classes.SMALL}
                    label="Valid image only"
                    checked={Boolean(state.hasImage)}
                    onChange={(e) =>
                      updateState({
                        hasImage: (e.target as HTMLInputElement).checked ? true : undefined,
                        page: 1,
                      })
                    }
                    style={{ margin: 0, whiteSpace: 'normal', lineHeight: 1.3 }}
                  />
                </div>
              </div>
            )}
          </div>

          {/* Pill groups (File Type & Search Scope) in a compact row */}
          {(hasPathCol || searchableCols.length > 0) && (
            <div style={{ display: 'flex', flexWrap: 'wrap', gap: '0.65rem 1.5rem', marginTop: '0.65rem' }}>
              {hasPathCol && (
                <div>
                  <label className="field-label">File Type</label>
                  <div style={{ display: 'flex', gap: '0.3rem', flexWrap: 'wrap' }}>
                    {EXT_OPTIONS.map((ext) => {
                      const isSelected = selectedExts.includes(ext);
                      return (
                        <Tag
                          key={ext}
                          interactive
                          minimal={!isSelected}
                          intent={isSelected ? Intent.PRIMARY : Intent.NONE}
                          onClick={() => toggleExt(ext)}
                          style={{ cursor: 'pointer', textTransform: 'uppercase', fontSize: '0.7rem' }}
                        >
                          {ext}
                        </Tag>
                      );
                    })}
                  </div>
                </div>
              )}

              {searchableCols.length > 0 && (
                <div>
                  <label className="field-label">Search Scope (Main Search Box)</label>
                  <div style={{ display: 'flex', gap: '0.3rem', flexWrap: 'wrap' }}>
                    {searchableCols.map((col) => {
                      const isChecked = isAllFields || currentFields.includes(col.name);
                      return (
                        <Tag
                          key={col.name}
                          interactive
                          minimal={!isChecked}
                          intent={isChecked ? Intent.SUCCESS : Intent.NONE}
                          onClick={() => toggleField(col.name)}
                          style={{ cursor: 'pointer', fontSize: '0.7rem' }}
                        >
                          {col.label}
                        </Tag>
                      );
                    })}
                  </div>
                </div>
              )}
            </div>
          )}

          <div
            style={{
              display: 'flex',
              justifyContent: 'flex-end',
              gap: '0.5rem',
              marginTop: '0.75rem',
              paddingTop: '0.5rem',
              borderTop: '1px solid var(--border-light)',
            }}
          >
            <Button
              minimal
              small
              icon="reset"
              text="Reset Filters"
              onClick={() => clearSearchFilters(updateState)}
            />
            <Button
              intent={Intent.PRIMARY}
              small
              icon="tick"
              text="Done"
              onClick={onToggle}
            />
          </div>
        </div>
      </Collapse>
    </div>
  );
};
