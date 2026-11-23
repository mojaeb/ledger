import { withStyles } from '../../material/withStyles.compat'
import { Button, alpha } from '@mui/material'
import Avatar from '@mui/material/Avatar'
import { useHistory } from 'react-router-dom'
import React, { useEffect, useState } from 'react'
import useReq from '../../utils/services/journals/useReq'
import useLoading, { LoadingView } from '../../utils/hooks/useLoading'
import useEnv from '../../utils/useEnv'
import { inventoryTypesURL } from '../../utils/urls'
import Dialog from '@mui/material/Dialog'
import DialogTitle from '@mui/material/DialogTitle'
import DialogContent from '@mui/material/DialogContent'
import List from '@mui/material/List'
import ListItem from '@mui/material/ListItem'
import ListItemAvatar from '@mui/material/ListItemAvatar'
import ArrowUpwardIcon from '@mui/icons-material/ArrowUpward'
import ArrowDownwardIcon from '@mui/icons-material/ArrowDownward'
import ListItemText from '@mui/material/ListItemText'
import DialogActions from '@mui/material/DialogActions'
import useRedirect from '../../utils/hooks/useRedirect'
import { ListAltOutlined } from '@mui/icons-material'

export const StyledPrimaryColorAvatar = withStyles((theme) => {
    return ({
        root: {
            backgroundColor: alpha(theme.palette.primary.main, 0.2),
            color: theme.palette.primary.main,
        },
    })
})(Avatar)
export const StyledSecondaryColorAvatar = withStyles((theme) => {
    return ({
        root: {
            backgroundColor: alpha(theme.palette.secondary.main, theme.palette.mode === 'dark' ? 0.4 : 0.2),
            color: theme.palette.secondary.main,
        },
    })
})(Avatar)


const InventoryTypeModal = ({ onClick, open }) => {
    const history = useHistory()
    const [types, setTypes] = useState([])
    const redirect = useRedirect()
    const [req] = useReq()
    const { loading, stopLoading, playLoading } = useLoading()
    const { dateFormat } = useEnv()
    useEffect(() => {
        if (open) {
            playLoading()
            req(inventoryTypesURL)
                .then(res => {
                    stopLoading()
                    setTypes(res.data.data)
                })
                .catch(() => {
                    stopLoading()
                })
        }
    }, [open])
    const handleSelectType = (type) => e => {
        onClick(type)
    }

    const handleCancel = () => {
        history.goBack()
    }
    // this handle going on js
    const handleGoToInventories = () => redirect('inventories')
    return (
        <Dialog open={open} fullWidth={true} onClose={handleCancel} maxWidth={'sm'}>
            <DialogTitle>انتخاب نوع برگه</DialogTitle>
            <DialogContent dividers style={{ height: 200, overflowY: 'auto', padding: 0 }}>
                <LoadingView loading={loading}/>
                <List>
                    {types.map((type, index) => (
                        <ListItem button={true} selected={type.selected} onClick={handleSelectType(type)} key={index}>
                            <ListItemAvatar>
                                {parseInt(type.effect) === -1 ? (
                                    <StyledSecondaryColorAvatar><ArrowUpwardIcon/></StyledSecondaryColorAvatar>
                                ) : <StyledPrimaryColorAvatar><ArrowDownwardIcon/></StyledPrimaryColorAvatar>}
                            </ListItemAvatar>
                            <ListItemText
                                primary={type.title}
                                secondary={type.description}
                            />
                        </ListItem>
                    ))}
                </List>
            </DialogContent>
            <DialogActions>
                <div style={{ display: 'flex', flex: 1, flexDirection: 'row', alignItems: 'center' }}>
                    <Button onClick={handleGoToInventories} color={'primary'}><ListAltOutlined/></Button>
                </div>
                <Button color={'primary'} onClick={handleCancel}>لغو</Button>
            </DialogActions>
        </Dialog>
    )
}


export default InventoryTypeModal