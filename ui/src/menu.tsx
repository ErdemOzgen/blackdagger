import React from 'react';
import { useHref, useNavigate } from 'react-router-dom';

export const OverviewStatus = React.createContext<(state: string) => void>(
  () => undefined
);

export function navigation(base: string) {
  return [
    { group: 'Workspace' },
    { key: 'overview', label: 'Dashboard', href: base + 'dashboard' },
    { key: 'flow', label: 'DAGs', href: base + 'dags' },
    { key: 'search', label: 'Search', href: base + 'search' },
    { group: 'Review' },
    { key: 'timeline', label: 'Timeline', href: base + 'dashboard#timeline' },
    { group: 'Help' },
    {
      key: 'docs',
      label: 'Documentation',
      href: 'https://blackdagger.readthedocs.io/en/latest/',
      external: true,
    },
  ];
}

// Keep real links for new tabs and let React Router handle ordinary clicks.
// Its navigate function changes identity across routes, unlike our shell.
export function useWorkspaceRoutes() {
  const base = useHref('/').replace(/\/?$/, '/');
  const navigate = useNavigate();
  const current = React.useRef(navigate);
  React.useLayoutEffect(() => {
    current.current = navigate;
  }, [navigate]);
  const follow = React.useCallback(
    (href: string) => {
      if (href.startsWith(base)) current.current('/' + href.slice(base.length));
    },
    [base]
  );
  return { base, follow };
}
