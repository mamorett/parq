export interface Config {
  parquet_file: string;
  columns: ColumnDef[];
  default_sort: SortDef;
  pagination: Pagination;
  thumbnail: ThumbnailConfig;
}

export interface ParquetEntry {
  path: string;
  name: string;
  columns?: ColumnDef[];
  default_sort?: SortDef;
  pagination?: Pagination;
  thumbnail?: ThumbnailConfig;
}

export interface MultiConfig {
  parquets: ParquetEntry[];
}

export interface ColumnDef {
  name: string;
  type: 'string' | 'int' | 'blob' | 'path';
  label: string;
  searchable: boolean;
  editable: boolean;
  sortable: boolean;
  copyable: boolean;
  hidden: boolean;
  format?: 'datetime';
  remap: Remap[];
  probe_dimensions: boolean;
}

export interface SortDef {
  column: string;
  order: 'asc' | 'desc';
}

export interface Pagination {
  default_page_size: number;
  page_size_options: number[];
}

export interface ThumbnailConfig {
  column: string;
  max_size: number;
  format: 'webp' | 'jpeg';
}

export interface Remap {
  pattern: string;
  replace: string;
}

export interface Row {
  index: number;
  columns: Record<string, any>;
  image_meta?: ImageMeta;
  matched_fields?: string[];
  snippet?: string;
  snippet_col?: string;
}

export interface ImageMeta {
  width: number;
  height: number;
  aspect: string;
  megapixels: number;
  file_size_kb: number;
  size_bytes?: number;
  mod_time?: string;
}

export interface RowsQuery {
  parquet?: string;
  q?: string;
  fields?: string;
  name?: string;
  pathFilter?: string;
  prompt?: string;
  meta?: string;
  colFilters?: Record<string, string>;
  subdirs?: string[];
  ext?: string;
  minSize?: number;
  maxSize?: number;
  fromDate?: string;
  toDate?: string;
  aspect?: string;
  hasImage?: boolean;
  sort?: string;
  order?: 'asc' | 'desc';
  page: number;
  size: number;
}

export interface Stats {
  total_rows: number;
  images_found: number;
  images_missing: number;
  date_range: Record<string, any>;
  file_size_bytes: number;
}

export interface RowsResponse {
  total: number;
  page: number;
  size: number;
  rows: Row[];
}
