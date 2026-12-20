import React from 'react';
import { createPortal } from 'react-dom';
import { useLocation } from 'react-router-dom';
import { ListWorkflowsResponse, WorkflowListItem } from '../models/api';
import { SchedulerStatus } from '../models';
import DashboardTimechart from '../components/molecules/DashboardTimechart';
import { AppBarContext } from '../contexts/AppBarContext';
import useSWR from 'swr';
import fetchJson from '../lib/fetchJson';
import { OverviewStatus, useWorkspaceRoutes } from '../menu';
import { renderOverview } from '../../../internal/management/web/overview.js';

const states: Record<SchedulerStatus, string> = {
  [SchedulerStatus.None]: 'idle',
  [SchedulerStatus.Running]: 'running',
  [SchedulerStatus.Error]: 'failed',
  [SchedulerStatus.Cancel]: 'cancelled',
  [SchedulerStatus.Success]: 'succeeded',
  [SchedulerStatus.Skipped_Unused]: 'skipped',
};
function summary(w: WorkflowListItem) {
  const state =
    w.Status && !w.ErrorT ? states[w.Status.Status] || 'unknown' : 'unknown';
  const observed = [w.Status?.FinishedAt, w.Status?.StartedAt].find(
    (s) => s && s !== '-' && !s.startsWith('0001')
  );
  return {
    workflowId: w.File.replace(/\.ya?ml$/i, ''),
    state,
    source:
      state === 'idle'
        ? 'definition'
        : state === 'unknown'
          ? 'unknown'
          : 'history',
    observed: observed || (state === 'idle' ? '' : '—'),
  };
}

export default function Dashboard() {
  const appBarContext = React.useContext(AppBarContext);
  const { base, follow } = useWorkspaceRoutes();
  const [chart] = React.useState(() => document.createElement('div'));
  const root = React.useRef<HTMLDivElement>(null);
  const { search, hash } = useLocation();
  const { data, error, mutate } = useSWR<ListWorkflowsResponse>(
    `/dags?limit=100&remoteNode=${encodeURIComponent(appBarContext.selectedRemoteNode || 'local')}`,
    async (url: string) => {
      const read = (page: number) =>
        fetchJson<ListWorkflowsResponse>(url + '&page=' + page);
      const first = await read(1);
      const items = [...(first.DAGs || [])];
      let partial = first.HasError;
      for (let page = 2; page <= first.PageCount; page++) {
        const next = await read(page);
        items.push(...(next.DAGs || []));
        partial ||= next.HasError;
      }
      return { ...first, DAGs: items, HasError: partial };
    },
    {
      refreshInterval: 10000,
    }
  );

  const updateStatus = React.useContext(OverviewStatus);
  React.useLayoutEffect(
    () => updateStatus(error ? 'Unavailable' : data ? 'API ready' : 'Opening…'),
    [updateStatus, data, error]
  );
  const { setTitle } = appBarContext;
  React.useEffect(() => setTitle('Workflows'), [setTitle]);
  React.useLayoutEffect(() => {
    if (!data || error || !root.current) return;
    const params = new URLSearchParams(search);
    const state = params.get('state') || '';
    const rows = (data.DAGs || [])
      .map(summary)
      .sort((a, b) => a.workflowId.localeCompare(b.workflowId));
    const counts: Record<string, number> = {};
    for (const w of rows) counts[w.state] = (counts[w.state] || 0) + 1;
    const filtered = rows.filter((w) => !state || state === w.state);
    const limit = 100;
    const page = Math.max(
      1,
      Math.min(
        Math.ceil(filtered.length / limit),
        Number.parseInt(params.get('page') || '1', 10) || 1
      )
    );
    function filter(key: string, n = 1) {
      const q = new URLSearchParams();
      if (key) q.set('state', key);
      if (n > 1) q.set('page', String(n));
      return base + 'dashboard' + (q.toString() ? '?' + q : '');
    }
    renderOverview(
      root.current,
      {
        counts,
        items: filtered.slice((page - 1) * limit, page * limit),
        partial: data.HasError,
        next: page * limit < filtered.length ? filter(state, page + 1) : null,
        previous: page > 1 ? filter(state, page - 1) : null,
      },
      {
        chart,
        state,
        filter,
        follow,
        refresh: () => mutate().catch(() => undefined),
        action: { label: 'Manage', href: base + 'dags' },
        workflow: (id: string) =>
          rows.some((w) => w.workflowId === id)
            ? base + 'dags/' + encodeURIComponent(id)
            : null,
      }
    );
  }, [data, error, search, base, follow, mutate, chart]);
  React.useEffect(() => {
    if (data && hash === '#timeline')
      document.getElementById('timeline')?.scrollIntoView();
  }, [data, hash]);
  if (error)
    return (
      <div role="alert">
        Workflow metrics are unavailable.{' '}
        <button onClick={() => void mutate().catch(() => undefined)}>
          Refresh
        </button>
      </div>
    );
  if (!data) return <div role="status">Loading workflow history…</div>;
  return (
    <>
      <div ref={root} />
      {createPortal(<DashboardTimechart data={data.DAGs || []} />, chart)}
    </>
  );
}
