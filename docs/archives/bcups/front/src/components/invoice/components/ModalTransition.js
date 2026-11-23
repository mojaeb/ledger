import React from 'react'
import Slide from '@mui/material/Slide'

const ModalTransition = React.forwardRef(function Transition(props, ref) {
    return <Slide direction="up" ref={ref} {...props} style={{transitionDelay: -100}} />
})


export default ModalTransition