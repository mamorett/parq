import { useQuery, keepPreviousData } from '@tanstack/react-query';
import { fetchRows } from '../api';
import type { RowsQuery } from '../types';

export function useRows(params: RowsQuery) {
  return useQuery({
    queryKey: ['rows', params.parquet || 'default', params],
    queryFn: () => fetchRows(params),
    enabled: !!params.size,
    staleTime: 30000,
    placeholderData: keepPreviousData,
  });
}
