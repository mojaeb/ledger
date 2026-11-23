import React from 'react'
import Typography from '@mui/material/Typography'
import DateLabel from '../shared/DateLabel'
import Divider from '@mui/material/Divider'
import Grid from '@mui/material/Grid'
import { teal } from '@mui/material/colors'
import { Bar, BarChart, CartesianGrid, Legend, ResponsiveContainer, Tooltip, XAxis } from 'recharts'
import { lightBlue } from '@mui/material/colors'
import { blue } from '@mui/material/colors'
import Paper from '@mui/material/Paper'



const data2 = [
    {
        name: 'ردیبهشت', uv: 4000, pv: 2400, amt: 2400, db: 200,
    },
    {
        name: 'خرداد', uv: 3000, pv: 1398, amt: 2210, db: 2600,
    },
    {
        name: 'تیر', uv: 2000, pv: 9800, amt: 2290, db: 2200,
    },
    {
        name: 'مرداد', uv: 2780, pv: 3908, amt: 2000, db: 2800,
    },
    {
        name: 'شهریور', uv: 1890, pv: 4800, amt: 2181, db: 4400,
    },
    {
        name: 'مهر', uv: 2390, pv: 3800, amt: 2500, db: 1400,
    },
]



export default function LeftBarchartOverview() {
    return (
        <Paper style={{ margin: 10, gridArea: "left", display: 'flex', flexDirection: 'column',}}>
            <header style={{padding: 10}}>
                <Typography style={{fontWeight: 'bold', fontSize: 13}}>حساب های دریافتنی و پرداختنی</Typography>
                <div style={{display: 'flex', flexDirection: 'row'}}>
                    <DateLabel date={new Date()} variant={"body2"} color={"textSecondary"} />
                </div>
            </header>
            <Divider/>
            <Grid container style={{paddingTop: 10, paddingBottom: 20, paddingLeft: 10, paddingRight: 10}}>
                {[...new Array(3)].map(() => (
                    <Grid item sm={6} style={{padding: '5px 10px'}}>
                        <div style={{display: 'flex', flexDirection: 'row', alignItems: 'center'}}>
                            <div style={{width: 12, height: 12, borderRadius: '50%', border: `3px solid ${teal['400']}`}}/>
                            &nbsp;
                            <Typography variant={'body1'} style={{fontSize: 20, fontWeight: 'bold'}}>
                                4,643,200
                            </Typography>
                        </div>
                        <Typography style={{fontSize: 12, color: '#bbb'}}>مجموع کل دریافتنی</Typography>
                    </Grid>
                ))}
            </Grid>
            <Divider/>
            <div style={{width: "100%", flex: 1}}>
                <ResponsiveContainer width={'100%'} height={'100%'}>
                    <BarChart
                        data={data2}
                    >
                        <CartesianGrid strokeDasharray="2 2"/>
                        <XAxis dataKey="name"/>
                        <Tooltip position={{x: 3, y: 34}}/>
                        <Legend/>
                        <Bar dataKey="pv" name={"درآمد"}  fill={lightBlue['700']}/>
                        <Bar dataKey="uv" name={"دریافتنی"} fill={blue['500']}/>
                        <Bar dataKey="db" name={"پرداختی"} fill={teal['300']}/>
                    </BarChart>
                </ResponsiveContainer>
            </div>
        </Paper>
    )
}