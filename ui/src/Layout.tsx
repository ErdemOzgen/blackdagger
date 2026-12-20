import logo from '../../internal/management/web/blackdagger.png';
import * as React from 'react';
import { createPortal } from 'react-dom';
import { createTheme, ThemeProvider } from '@mui/material/styles';
import { useLocation } from 'react-router-dom';
import { mountWorkspace } from '../../internal/management/web/workspace.js';
import '../../internal/management/web/workspace.css';
import { addSystemTerminal } from '../../internal/management/web/system-terminal.js';
import '../../internal/management/web/system-terminal.css';
import { AppBarContext } from './contexts/AppBarContext';
import { OverviewStatus, navigation, useWorkspaceRoutes } from './menu';

const mdTheme = createTheme({
  palette: {
    mode: 'dark',
    primary: { main: '#90caf9' },
    divider: '#414141',
    background: { default: '#121212', paper: '#1e1e1e' },
    text: { primary: '#fffefe', secondary: '#cccccc' },
  },
  typography: {
    fontFamily: '"BD Inter",Inter,system-ui,sans-serif',
    h4: { fontSize: 34, fontWeight: 600 },
  },
  components: {
    MuiPaper: { styleOverrides: { root: { backgroundImage: 'none' } } },
    MuiTableCell: { styleOverrides: { root: { fontSize: 14 } } },
  },
});

type DashboardContentProps = {
  title: string;
  navbarColor: string;
  version: string;
  children?: React.ReactNode;
};

export default function Layout({
  title,
  navbarColor,
  version,
  children,
}: DashboardContentProps) {
  const root = React.useRef<HTMLDivElement>(null);
  const [shell, setShell] = React.useState<ReturnType<typeof mountWorkspace>>();
  const [status, setStatus] = React.useState('Opening…');
  const { base, follow } = useWorkspaceRoutes();
  const { pathname, search, hash } = useLocation();
  const { selectedRemoteNode, selectRemoteNode, remoteNodes } =
    React.useContext(AppBarContext);
  const active = pathname.startsWith('/dags')
    ? 'flow'
    : pathname.startsWith('/search')
      ? 'search'
      : 'overview';
  React.useLayoutEffect(() => {
    const frame = mountWorkspace(root.current!, {
      logo,
      edition: 'Server edition',
      version,
      color: navbarColor,
      navigation: navigation(base),
      follow,
    });
    setShell(frame);
    return () => frame.destroy();
  }, [base, follow, navbarColor, version]);
  React.useLayoutEffect(() => {
    if (!shell || selectedRemoteNode !== 'local') return;
    if (document.getElementById('root')?.dataset.systemTerminal !== 'enabled')
      return;
    const timeline = root.current?.querySelector('[data-key="timeline"]');
    if (timeline) return addSystemTerminal(timeline, base + 'system-terminal');
  }, [shell, selectedRemoteNode, base]);
  React.useLayoutEffect(() => {
    if (!shell) return;
    shell.select(
      active === 'overview' && hash === '#timeline' ? 'timeline' : active
    );
    shell.view.dataset.page = active;
    const message = active === 'overview' ? status : 'Server edition';
    shell.ready.toggleAttribute('data-offline', message === 'Unavailable');
    shell.ready.textContent = (message === 'API ready' ? '●  ' : '') + message;
  }, [shell, active, status, hash]);
  React.useEffect(() => {
    if (!shell) return;
    if (hash === '#timeline')
      document.getElementById('timeline')?.scrollIntoView();
    else {
      window.scrollTo(0, 0);
      shell.view.focus({ preventScroll: true });
    }
  }, [pathname, search, hash, shell]);
  return (
    <ThemeProvider theme={mdTheme}>
      <OverviewStatus.Provider value={setStatus}>
        <div ref={root} id="workspace" />
        {shell &&
          createPortal(
            <>
              {title && title.toLowerCase() !== 'blackdagger' && (
                <span>{title}</span>
              )}
              <select
                aria-label="Node"
                value={selectedRemoteNode}
                onChange={(e) => selectRemoteNode(e.target.value)}
              >
                {remoteNodes.map((node) => (
                  <option key={node} value={node}>
                    {node}
                  </option>
                ))}
              </select>
            </>,
            shell.project
          )}
        {shell &&
          createPortal(
            active === 'overview' ? (
              children
            ) : (
              <div className="bd-legacy">{children}</div>
            ),
            shell.view
          )}
      </OverviewStatus.Provider>
    </ThemeProvider>
  );
}
