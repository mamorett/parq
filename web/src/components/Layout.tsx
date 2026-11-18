import type { Config } from '../types';
import { Sidebar } from './Sidebar';
import { RowList } from './RowList';
import { useUrlState } from '../hooks/useUrlState';

interface LayoutProps {
  schema: Config;
  parquetName?: string;
  isAdvancedOpen: boolean;
  onToggleAdvanced: () => void;
}

export function Layout({ schema, parquetName, isAdvancedOpen, onToggleAdvanced }: LayoutProps) {
  const { state } = useUrlState();
  const hasPathCol = schema.columns.some((c) => c.type === 'path');

  return (
    <div className="app-layout">
      {hasPathCol && (
        <div className="sidebar">
          <Sidebar schema={schema} parquetName={parquetName} />
        </div>
      )}
      <div className="main-content">
        {state.size > 0 && (
          <RowList
            schema={schema}
            parquetName={parquetName || undefined}
            isAdvancedOpen={isAdvancedOpen}
            onToggleAdvanced={onToggleAdvanced}
          />
        )}
      </div>
    </div>
  );
}
