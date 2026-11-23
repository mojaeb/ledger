import React from 'react'
import MenuItem from '@mui/material/MenuItem'
import { UNIT_TYPES } from '../utils/enums'
import Typography from '@mui/material/Typography'
import { makeStyles } from 'tss-react/mui'
import StyledMenu from './StyledMenu'


const useStyles = makeStyles()(theme => ({
    aboutMenu: {
        padding: 10,
        backgroundColor: theme.palette.grey[50],
        borderTop: `1px solid ${theme.palette.grey[100]}`,

    },
}))


export default function UnitsMenu(
    {
        open,
        onClose,
        anchorEl,
        onClickUnit,
        onClickBigUnit,
        selected,
        unitName,
        bigUnitName,
        ratio,
    }) {
    const { classes } = useStyles()
    return (
        <StyledMenu
            open={open}
            onClose={onClose}
            anchorEl={anchorEl}
            keepMounted
            anchorOrigin={{
                vertical: 'bottom',
                horizontal: 'center',
            }}
            transformOrigin={{
                vertical: 'top',
                horizontal: 'center',
            }}
        >
            <MenuItem
                onClick={onClickUnit}
                selected={selected === UNIT_TYPES.unit}
            >
                {unitName}
            </MenuItem>
            <MenuItem
                onClick={onClickBigUnit}
                selected={selected === UNIT_TYPES.bigUnit}
            >
                {bigUnitName}
            </MenuItem>

            <div className={classes.aboutMenu}>
                <Typography
                    noWrap
                    variant={'body2'}
                    color={'primary'}
                >هر {bigUnitName} {ratio} {unitName}
                </Typography>
            </div>
        </StyledMenu>
    )
}