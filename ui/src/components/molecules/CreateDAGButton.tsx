import { useNavigate } from 'react-router-dom';
import { Button } from '@mui/material';
import React from 'react';
import { AppBarContext } from '../../contexts/AppBarContext';

function CreateDAGButton() {
  const navigate = useNavigate();
  const appBarContext = React.useContext(AppBarContext);
  return (
    <Button
      variant="outlined"
      size="small"
      sx={{
        width: '100px',
      }}
      onClick={async () => {
        const name = window.prompt('Please input the new DAG name', '');
        if (name === null) {
          return;
        }
        if (name === '') {
          alert('File name cannot be empty');
          return;
        }
        if (/[\s/\\?#]/.test(name) || /^\.+(?:\.yaml)?$/.test(name)) {
          alert('File name cannot contain spaces or path separators');
          return;
        }
        const resp = await fetch(
          `${getConfig().apiURL}/dags?remoteNode=${
            appBarContext.selectedRemoteNode || 'local'
          }`,
          {
            method: 'POST',
            mode: 'cors',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
              action: 'new',
              value: name,
            }),
          }
        );
        if (resp.ok) {
          navigate(
            '/dags/' + encodeURIComponent(name.replace(/\.yaml$/, '')) + '/spec'
          );
        } else {
          const e = await resp.text();
          alert(e);
        }
      }}
    >
      New
    </Button>
  );
}
export default CreateDAGButton;
