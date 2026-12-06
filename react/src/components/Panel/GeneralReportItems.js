import React from 'react'
import { teal } from '@mui/material/colors'
import { blue } from '@mui/material/colors'
import Grid from '@mui/material/Grid'
import Paper from '@mui/material/Paper'
import { alpha } from '@mui/material'
import CallReceivedIcon from '@mui/icons-material/CallReceived'
import Typography from '@mui/material/Typography'
import { Line, LineChart, ResponsiveContainer } from 'recharts'

const OVERVIEW_BACKGROUND_VARIANTS = {
    contained: 'contained',
    text: 'text',
}


const data = [
    {
        name: 'Page A', uv: 4000, pv: 2400, amt: 2400,
    },
    {
        name: 'Page B', uv: 3000, pv: 1398, amt: 2210,
    },
    {
        name: 'Page C', uv: 2000, pv: 9800, amt: 2290,
    },
    {
        name: 'Page D', uv: 2780, pv: 3908, amt: 2000,
    },
    {
        name: 'Page E', uv: 1890, pv: 4800, amt: 2181,
    },
    {
        name: 'Page F', uv: 2390, pv: 3800, amt: 2500,
    },
    {
        name: 'Page G', uv: 3490, pv: 4300, amt: 2100,
    },
]



const OverViewItem = ({ color, variant }) => {
    return (
        <Grid item sm={3} style={{ padding: 10, height: "100%" }}>
            <Paper style={{
                backgroundColor: variant === OVERVIEW_BACKGROUND_VARIANTS.contained ? color : null,
                color: variant === OVERVIEW_BACKGROUND_VARIANTS.contained ? '#fff' : color,
                display: 'flex',
                flexDirection: 'column',
                height: "100%"
            }}>
                <div style={{ display: 'flex', flexDirection: 'row', alignItems: 'center', padding: 20}}>
                    <div style={{
                        backgroundColor: variant === OVERVIEW_BACKGROUND_VARIANTS.contained ? '#00000022' : alpha(color, 0.3),
                        padding: 8,
                        borderRadius: 0,
                        display: 'flex',
                        justifyContent: 'center',
                        alignItems: 'center',
                    }}>
                        <CallReceivedIcon/>
                    </div>
                    <div style={{ paddingRight: 10 }}>
                        <Typography variant={'body1'}>name that over view</Typography>
                        <Typography variant={'body2'} style={{ opacity: 0.7, fontSize: '0.9em' }}>name that over
                            view</Typography>
                    </div>
                </div>
                <div style={{flex: 1, paddingBottom: 20}}>
                    <ResponsiveContainer width={'100%'} height={"100%"}>
                        <LineChart data={data} margin={{ top: 2, right: 2, left: 2, bottom: 2 }}>
                            <Line type="monotone" dataKey="pv"
                                  stroke={variant === OVERVIEW_BACKGROUND_VARIANTS.contained ? '#fff' : color}
                                  strokeWidth={2}/>
                        </LineChart>
                    </ResponsiveContainer>
                </div>
            </Paper>
        </Grid>
    )
}

OverViewItem.defaultProps = {
    variant: OVERVIEW_BACKGROUND_VARIANTS.contained,
}



export default function GeneralReportItems() {
    return (
        <Grid container direction={'row'} style={{height: "100%", gridArea: "top"}}>
            <OverViewItem color={teal['400']}/>
            <OverViewItem color={blue['600']}/>
            <OverViewItem color={teal['400']} variant={OVERVIEW_BACKGROUND_VARIANTS.text}/>
            <OverViewItem color={blue['600']} variant={OVERVIEW_BACKGROUND_VARIANTS.text}/>
        </Grid>
    )
}