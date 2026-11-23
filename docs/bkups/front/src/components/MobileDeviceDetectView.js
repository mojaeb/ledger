import React from 'react'
import useDeviceDetect from '../utils/hooks/useDeviceDetect'
import { primaryColor } from '../material/themes/light.theme'
import CloudIcon from '@mui/icons-material/Cloud'
import { Typography } from '@mui/material'


function MobileDeviceDetectView({children}) {
    const {isMobile} = useDeviceDetect();
    if (isMobile) {
        //import css dynamic
        const _ = import('./../sass/mobile-device-placeholder-page.css')
        const container = {
            margin: 0,
            padding: 0,
            boxSizing: 'border-box',
            backgroundSize: 'cover',
            backgroundImage: `linear-gradient( ${primaryColor[500]}88, ${primaryColor[500]} ),url('/assets/images/Mobile-User.jpeg')`,
            height: '100vh',
            width: '100%',
            fontFamily: 'Vazir',
            textShadow: '1px 1px 1px #00000088',
            display: 'flex',
            flexDirection: 'column',
            justifyContent: 'space-between'
        }
        return (
            <div  style={container}>
                <div style={{backgroundColor: '#00000011', color: '#fff', display: 'flex', flexDirection: 'row', padding: 10}}>
                    <CloudIcon color={'#fff'}/>&nbsp;&nbsp;
                    <b style={{fontSize: 20}}>ابرداریک</b>
                </div>
                <div style={{backgroundColor:'#00000033', margin: 10, padding: 10, borderRadius: 8,color: '#fff', fontSize: 20, textShadow: '1px 1px 1px #000', textAlign: 'center'}}>
                    <b>نسخه موبایل در حال توسعه است تا آن زمان از نسخه دسکتاپ استفاده نمایید</b>
                </div>
                <div style={{padding: 20, display: 'flex', flexDirection: 'row', justifyContent: 'center'}}>
                    <b style={{padding: '1px 15px', textShadow: '0 0 black', fontSize: 12, boxShadow: '0px 0px 5px #00000044', backgroundColor: '#fff', borderRadius: 5}}>Darikcloud v0.5</b>
                </div>
            </div>
        )
    }
    return children
}

export default MobileDeviceDetectView