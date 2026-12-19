import { Typography } from '@mui/material';
import React from 'react';

type Props = {
  title: string;
  color: string | undefined;
  value: string | number;
};

function DashboardMetric({ title, color, value }: Props) {
  return (
    <React.Fragment>
      <Typography variant="body2" color="text.secondary">
        {title}
      </Typography>
      <Typography component="p" variant="h4" color={color} sx={{ mt: 1 }}>
        {value}
      </Typography>
    </React.Fragment>
  );
}

export default DashboardMetric;
