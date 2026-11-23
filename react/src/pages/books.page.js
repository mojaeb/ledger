import React, { useState } from 'react'
import { Card, CssBaseline, Fab, Grid, useTheme, Zoom } from '@mui/material'
import { booksStyle } from '../material/styles/initial.style'
import InputBook from '../components/books/input.book.component'
import SelectBook from '../components/books/select.book.component'
import TopNavigation from '../components/Topnavigation.component'
import AddIcon from '@mui/icons-material/Add'
import ListIcon from '@mui/icons-material/List'
//books page getting data from the redux store and display in te child components
const BooksPage = () => {
    const [status, changeStatus] = useState(false)
    const { classes } = booksStyle()
    const theme = useTheme()
    const transitionDuration = {
        enter: theme.transitions.duration.enteringScreen,
        exit: theme.transitions.duration.leavingScreen,
    }

    const fabAdd = {
        color: "primary",
        className: classes.fab,
        icon: <AddIcon />,
        label: "Add",
    }

    const fabList = {
        color: "secondary",
        className: classes.fab,
        icon: <ListIcon />,
        label: "List",
    }
    let fab = status ? fabList : fabAdd

    return (
        <React.Fragment>
            <CssBaseline/>
            <TopNavigation name="books" position="fixed" hasDrawer={false} isBookPage={true} />
            <Grid container justify="center" alignItems="flex-start" style={{ marginTop: 50}}>
                <Grid item xs={11} md={4} lg={3}>
                    <Card style={{marginTop: 200, marginBottom: 50 }}>
                        {status ? <InputBook onBack={() => changeStatus(false)} /> : <SelectBook />}
                    </Card>
                </Grid>
            </Grid>
            <Zoom
                key={fab.color}
                in={true}
                timeout={transitionDuration}
                style={{
                    transitionDelay: `${ transitionDuration.exit}ms`,
                }}
                unmountOnExit
            >
                <Fab aria-label={fab.label} className={fab.className} color={fab.color} onClick={() => changeStatus(!status)}>
                    {fab.icon}
                </Fab>
            </Zoom>
        </React.Fragment>
    )
}
export default BooksPage
