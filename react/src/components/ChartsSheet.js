import React from 'react';
import {Pie} from 'react-chartjs-2';
import { useTheme } from '@mui/material'

// const {Pie} = React.lazy(() => import("react-chartjs-2"))


export default function ChartSheet({data, isNegative, hasOther, colors}) {
    const theme = useTheme();

    const dataset = {
        labels: data.map(i => i['account_name']),
        datasets: [{
            data: data.map(i => Math.abs(i.balance)),
            backgroundColor: colors,
            hoverBackgroundColor: colors,
        }]
    };
    return (
            <Pie
                data={dataset}
                type={"normal"}
                width={'100%'}
                height={"100%"}
                options={{legend: false}}
            />
    );
}