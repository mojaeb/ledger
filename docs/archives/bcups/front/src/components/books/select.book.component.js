import React, { useEffect, useState } from 'react'
import { Divider, Grid, List, ListItem, ListItemText, Typography } from '@mui/material'
import { useDispatch } from 'react-redux'
import { handleSelectionBook } from '../../services/actions/view.action'
import { useTranslation } from 'react-i18next'
import useLoading, { LoadingView } from '../../utils/hooks/useLoading'
import useReq from '../../utils/services/journals/useReq'
import useRedirect from '../../utils/hooks/useRedirect'
import { getBooksURL } from '../../utils/urls'

export default function SelectBook() {
    const { t } = useTranslation()
    const [bookList, setBookList] = useState([])
    const { loading, stopLoading, playLoading } = useLoading()
    const [req] = useReq()
    const dispatch = useDispatch()
    const redirect = useRedirect()

    function handleGetState() {
        playLoading()
        req(getBooksURL)
            .then(res => {
                setBookList(res.data.data)
                stopLoading()
            })
    }

    useEffect(() => {
        handleGetState()
    }, [])

    function handleRedirect(name, id) {
        handleSelectionBook(dispatch, name, id)
        playLoading()
        setTimeout(() => {
            redirect('/')
        }, 2000)
    }

    return (
        <div>
            <div>
                <Typography variant="h5" style={{ textAlign: 'center', padding: 7 }}>
                    {' '}
                    {t('book.selection')}
                </Typography>
                <LoadingView loading={loading}/>
                <Divider/>
                <List component="nav" aria-label="books box" style={{ maxHeight: 250,minHeight: 250, overflow: 'auto' }}>
                    {bookList.map((params, index) => {
                        return (
                            <ListItem button key={index} onClick={() => handleRedirect(params.name, params.id)}>
                                <Grid justify="space-between" alignItems="center" container>
                                    <Grid item>
                                        <ListItemText primary={params.name} style={{ flexGrow: 1 }}/>
                                    </Grid>
                                </Grid>
                            </ListItem>
                        )
                    })}
                </List>
            </div>

        </div>
    )
}
