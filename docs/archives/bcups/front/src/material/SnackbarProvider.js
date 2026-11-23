import React from 'react'
import { SnackbarProvider as Provider } from 'notistack'


export default function SnackbarProvide({children}) {

    return (
        <Provider anchorOrigin={{ vertical: 'bottom', horizontal: 'center' }}>
            {children}
        </Provider>
    )
}