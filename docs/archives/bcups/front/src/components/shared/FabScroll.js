import React, { useRef, useState } from 'react'
import { Fab, Zoom } from '@mui/material'
import AddIcon from '@mui/icons-material/Add'
import useTheme from '@mui/material/styles/useTheme'

function FabScroll({ show, onClick, Icon,isAddButton, style, bottomSpacing, sideSpacing}) {
    const theme = useTheme()
    return (
        <Zoom in={show}>
            <Fab
                onClick={onClick}
                // size={'small'}
                style={{
                    position: 'absolute',
                    bottom: theme.spacing(bottomSpacing || 5),
                    left: theme.spacing(sideSpacing || 5),
                    ...style
                }}
                color={'primary'}
            >
                {Icon ? <Icon/> : isAddButton ? <AddIcon/> : null}
            </Fab>
        </Zoom>
    )
}

export const useFabScroll = () => {
    const [showFab, setShowFab] = useState(true)
    const ref = useRef()

    const onScroll = e => {
        if (e.target.scrollTop) {
            const topSize = ref.current.offsetHeight - e.target.offsetHeight
            const scrollPosition = Math.ceil(e.target.scrollTop)
            // console.log(ref.current.offsetHeight , e.target.offsetHeight, topSize)
            setShowFab(topSize > scrollPosition)
        }
    }

    return [showFab, ref, onScroll, setShowFab]
}

export default FabScroll