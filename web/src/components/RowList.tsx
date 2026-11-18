import type { Config } from '../types';
import { useRows } from '../hooks/useRows';
import { useUrlState, clearSearchFilters, countActiveFilters } from '../hooks/useUrlState';
import { RowCard } from './RowCard';
import { PaginationBar } from './PaginationBar';
import { AdvancedSearchPanel } from './AdvancedSearchPanel';
import { Button, NonIdealState, Spinner } from '@blueprintjs/core';

interface RowListProps {
  schema: Config;
  parquetName?: string;
  isAdvancedOpen: boolean;
  onToggleAdvanced: () => void;
}

export function RowList({ schema, parquetName, isAdvancedOpen, onToggleAdvanced }: RowListProps) {
  const { state, updateState } = useUrlState();
  const { data, isLoading, isRefetching, error } = useRows({ ...state, parquet: parquetName || undefined });

  const searchPanel = (
    <AdvancedSearchPanel
      schema={schema}
      state={state}
      updateState={updateState}
      isOpen={isAdvancedOpen}
      onToggle={onToggleAdvanced}
      totalResults={data?.total}
    />
  );

  if (isLoading) {
    return (
      <div>
        {searchPanel}
        <div style={{ padding: '2rem', textAlign: 'center' }}><Spinner /></div>
      </div>
    );
  }

  if (error) {
    return (
      <div>
        {searchPanel}
        <NonIdealState icon="error" title="Error loading rows" description={(error as Error).message} />
      </div>
    );
  }

  if (!data || data.rows.length === 0) {
    return (
      <div>
        {searchPanel}
        <NonIdealState
          icon="search"
          title="No results found"
          description="Try adjusting your filters or search term."
          action={
            state.q || countActiveFilters(state) > 0 ? (
              <Button icon="reset" onClick={() => clearSearchFilters(updateState)}>
                Clear Filters
              </Button>
            ) : undefined
          }
        />
      </div>
    );
  }

  return (
    <div>
      {searchPanel}
      {isRefetching && (
        <div
          style={{
            height: '3px',
            backgroundColor: 'var(--accent-primary)',
            marginBottom: '0.5rem',
            animation: 'refetch-pulse 0.8s ease-in-out infinite',
          }}
        />
      )}
      <PaginationBar total={data.total} />
      <div className="row-card-list" style={{ margin: '1rem 0' }}>
        {data.rows.map((row) => (
          <RowCard key={row.index} row={row} schema={schema} parquetName={parquetName} />
        ))}
      </div>
      <PaginationBar total={data.total} />
    </div>
  );
}
