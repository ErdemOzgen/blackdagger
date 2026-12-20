import { useNavigate } from 'react-router-dom';
import React from 'react';
import { Button, Stack } from '@mui/material';
import { AppBarContext } from '../../contexts/AppBarContext';

type Props = {
  name: string;
};

function DAGEditButtons({ name }: Props) {
  const navigate = useNavigate();
  const appBarContext = React.useContext(AppBarContext);
  return (
    <Stack direction="row" spacing={1}>
      <Button
        onClick={async () => {
          const val = window.prompt('Please input the new DAG name', '');
          if (!val) {
            return;
          }
          if (/[\s/\\?#]/.test(val) || /^\.+(?:\.yaml)?$/.test(val)) {
            alert('DAG name cannot contain spaces or path separators');
            return;
          }
          const url = `${getConfig().apiURL}/dags/${encodeURIComponent(name)}?remoteNode=${
            appBarContext.selectedRemoteNode || 'local'
          }`;
          const resp = await fetch(url, {
            method: 'POST',
            headers: {
              'Content-Type': 'application/json',
            },
            body: JSON.stringify({
              action: 'rename',
              value: val,
            }),
          });
          if (resp.ok) {
            navigate('/dags/' + encodeURIComponent(val.replace(/\.yaml$/, '')));
          } else {
            const e = await resp.text();
            alert(e);
          }
        }}
      >
        Rename
      </Button>
      <Button
        onClick={async () => {
          if (!confirm('Are you sure to delete the DAG?')) {
            return;
          }
          const url = `${getConfig().apiURL}/dags/${encodeURIComponent(name)}`;
          const resp = await fetch(url, {
            method: 'DELETE',
            headers: {
              'Content-Type': 'application/json',
            },
          });
          if (resp.ok) {
            navigate('/dags/');
          } else {
            const e = await resp.text();
            alert(e);
          }
        }}
      >
        Delete
      </Button>
    </Stack>
  );
}

export default DAGEditButtons;
