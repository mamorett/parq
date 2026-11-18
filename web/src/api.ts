import type { Config, RowsQuery, RowsResponse, Stats } from './types';

const API_BASE = '/api';

export async function fetchSchema(parquetName?: string): Promise<Config> {
  const url = new URL(`${API_BASE}/schema`, window.location.origin);
  if (parquetName) url.searchParams.set('parquet', parquetName);
  const res = await fetch(url.toString());
  if (!res.ok) throw new Error('Failed to fetch schema');
  return res.json();
}

export async function fetchParquets(): Promise<string[]> {
  const res = await fetch(`${API_BASE}/parquets`);
  if (!res.ok) throw new Error('Failed to fetch parquets');
  const data = await res.json();
  return data.parquets || [];
}

export async function fetchStats(parquetName?: string): Promise<Stats> {
  const url = new URL(`${API_BASE}/stats`, window.location.origin);
  if (parquetName) url.searchParams.set('parquet', parquetName);
  const res = await fetch(url.toString());
  if (!res.ok) throw new Error('Failed to fetch stats');
  return res.json();
}

export async function fetchRows(params: RowsQuery): Promise<RowsResponse> {
  const url = new URL(`${window.location.origin}${API_BASE}/rows`);
  url.searchParams.set('page', params.page.toString());
  url.searchParams.set('size', params.size.toString());
  if (params.sort) url.searchParams.set('sort', params.sort);
  if (params.order) url.searchParams.set('order', params.order);
  if (params.q) url.searchParams.set('q', params.q);
  if (params.fields) url.searchParams.set('fields', params.fields);
  if (params.name) url.searchParams.set('name', params.name);
  if (params.pathFilter) url.searchParams.set('pathFilter', params.pathFilter);
  if (params.prompt) url.searchParams.set('prompt', params.prompt);
  if (params.meta) url.searchParams.set('meta', params.meta);
  if (params.colFilters) {
    Object.entries(params.colFilters).forEach(([k, v]) => {
      if (v) url.searchParams.set(`col.${k}`, v);
    });
  }
  if (params.ext) url.searchParams.set('ext', params.ext);
  if (params.minSize != null && params.minSize > 0) url.searchParams.set('minSize', params.minSize.toString());
  if (params.maxSize != null && params.maxSize > 0) url.searchParams.set('maxSize', params.maxSize.toString());
  if (params.fromDate) url.searchParams.set('fromDate', params.fromDate);
  if (params.toDate) url.searchParams.set('toDate', params.toDate);
  if (params.aspect) url.searchParams.set('aspect', params.aspect);
  if (params.hasImage !== undefined) url.searchParams.set('hasImage', params.hasImage ? 'true' : 'false');
  if (params.parquet) url.searchParams.set('parquet', params.parquet);
  if (params.subdirs) {
    params.subdirs.forEach(s => url.searchParams.append('subdir', s));
  }

  const res = await fetch(url.toString());
  if (!res.ok) throw new Error('Failed to fetch rows');
  return res.json();
}

export async function updateRow(index: number, columns: Record<string, any>, parquetName?: string): Promise<void> {
  const url = new URL(`${API_BASE}/rows/${index}`, window.location.origin);
  if (parquetName) url.searchParams.set('parquet', parquetName);
  const res = await fetch(url.toString(), {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(columns),
  });
  if (!res.ok) throw new Error('Failed to update row');
}

export async function deleteRow(index: number, parquetName?: string): Promise<void> {
  const url = new URL(`${API_BASE}/rows/${index}`, window.location.origin);
  if (parquetName) url.searchParams.set('parquet', parquetName);
  const res = await fetch(url.toString(), {
    method: 'DELETE',
  });
  if (!res.ok) throw new Error('Failed to delete row');
}

export async function fetchSubdirs(column: string, parquetName?: string): Promise<string[]> {
  const url = new URL(`${API_BASE}/subdirs`, window.location.origin);
  url.searchParams.set('col', column);
  if (parquetName) url.searchParams.set('parquet', parquetName);
  const res = await fetch(url.toString());
  if (!res.ok) throw new Error('Failed to fetch subdirs');
  const data = await res.json();
  return data.subdirs;
}

export function getThumbnailUrl(index: number, column?: string, parquetName?: string): string {
  const url = new URL(`${window.location.origin}${API_BASE}/thumbnail`);
  url.searchParams.set('idx', index.toString());
  if (column) url.searchParams.set('col', column);
  if (parquetName) url.searchParams.set('parquet', parquetName);
  return url.toString();
}

export function getFileUrl(index: number, column?: string, parquetName?: string): string {
  const url = new URL(`${window.location.origin}${API_BASE}/file`);
  url.searchParams.set('idx', index.toString());
  if (column) url.searchParams.set('col', column);
  if (parquetName) url.searchParams.set('parquet', parquetName);
  return url.toString();
}

export function getFileDownloadUrl(index: number, column?: string, parquetName?: string): string {
  const url = new URL(`${window.location.origin}${API_BASE}/file`);
  url.searchParams.set('idx', index.toString());
  if (column) url.searchParams.set('col', column);
  if (parquetName) url.searchParams.set('parquet', parquetName);
  url.searchParams.set('dl', '1');
  return url.toString();
}

export function getDownloadUrl(index: number, parquetName?: string): string {
  const url = new URL(`${API_BASE}/rows/${index}/download`, window.location.origin);
  if (parquetName) url.searchParams.set('parquet', parquetName);
  return url.toString();
}
