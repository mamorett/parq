import { useSearchParams } from 'react-router-dom';
import { useCallback, useMemo } from 'react';
import type { RowsQuery } from '../types';

export interface UrlState extends RowsQuery {
  showStats: boolean;
}

export function countActiveFilters(state: UrlState): number {
  let count = 0;
  if (state.fields && state.fields !== 'all') count++;
  if (state.name) count++;
  if (state.pathFilter) count++;
  if (state.prompt) count++;
  if (state.meta) count++;
  if (state.colFilters) {
    count += Object.values(state.colFilters).filter(Boolean).length;
  }
  if (state.ext) count++;
  if (state.minSize != null && state.minSize > 0) count++;
  if (state.maxSize != null && state.maxSize > 0) count++;
  if (state.fromDate) count++;
  if (state.toDate) count++;
  if (state.aspect) count++;
  if (state.hasImage !== undefined) count++;
  return count;
}

export function clearSearchFilters(updateState: (updates: Partial<UrlState>) => void) {
  updateState({
    q: '',
    fields: undefined,
    name: undefined,
    pathFilter: undefined,
    prompt: undefined,
    meta: undefined,
    colFilters: undefined,
    subdirs: [],
    ext: undefined,
    minSize: undefined,
    maxSize: undefined,
    fromDate: undefined,
    toDate: undefined,
    aspect: undefined,
    hasImage: undefined,
    page: 1,
  });
}

export function useUrlState() {
  const [searchParams, setSearchParams] = useSearchParams();

  const state: UrlState = useMemo(() => {
    const colFilters: Record<string, string> = {};
    searchParams.forEach((value, key) => {
      if (key.startsWith('col.') && value) {
        colFilters[key.slice(4)] = value;
      }
    });

    const hasImageParam = searchParams.get('hasImage');

    return {
      page: parseInt(searchParams.get('page') || '1', 10),
      size: parseInt(searchParams.get('size') || '0', 10), // 0 means use default from schema
      sort: searchParams.get('sort') || undefined,
      order: (searchParams.get('order') as 'asc' | 'desc') || undefined,
      q: searchParams.get('q') || searchParams.get('search') || '',
      fields: searchParams.get('fields') || searchParams.get('search_col') || undefined,
      name: searchParams.get('name') || undefined,
      pathFilter: searchParams.get('pathFilter') || undefined,
      prompt: searchParams.get('prompt') || undefined,
      meta: searchParams.get('meta') || undefined,
      colFilters: Object.keys(colFilters).length > 0 ? colFilters : undefined,
      subdirs: searchParams.getAll('subdir'),
      ext: searchParams.get('ext') || undefined,
      minSize: searchParams.get('minSize') ? Number(searchParams.get('minSize')) : undefined,
      maxSize: searchParams.get('maxSize') ? Number(searchParams.get('maxSize')) : undefined,
      fromDate: searchParams.get('fromDate') || undefined,
      toDate: searchParams.get('toDate') || undefined,
      aspect: searchParams.get('aspect') || undefined,
      hasImage: hasImageParam !== null ? hasImageParam === 'true' : undefined,
      showStats: searchParams.get('showStats') === 'true',
    };
  }, [searchParams]);

  const updateState = useCallback(
    (updates: Partial<UrlState>) => {
      setSearchParams((prev) => {
        const nextParams = new URLSearchParams(prev);
        if ('q' in updates) nextParams.delete('search');
        if ('fields' in updates) nextParams.delete('search_col');

        Object.entries(updates).forEach(([key, value]) => {
          if (key === 'colFilters') {
            Array.from(nextParams.keys()).forEach((k) => {
              if (k.startsWith('col.')) nextParams.delete(k);
            });
            if (value && typeof value === 'object') {
              Object.entries(value as Record<string, string>).forEach(([colName, colVal]) => {
                if (colVal) nextParams.set(`col.${colName}`, colVal);
              });
            }
            return;
          }

          const paramKey = key === 'subdirs' ? 'subdir' : key;

          if (value === undefined || value === '' || value === null) {
            nextParams.delete(paramKey);
          } else if (Array.isArray(value)) {
            nextParams.delete(paramKey);
            value.forEach((v) => nextParams.append(paramKey, v));
          } else {
            nextParams.set(paramKey, value.toString());
          }
        });
        return nextParams;
      });
    },
    [setSearchParams]
  );

  return { state, updateState };
}
