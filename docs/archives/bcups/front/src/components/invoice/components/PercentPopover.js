import React from 'react'
import NumberField from '../../InputFields/NumberField'
import Button from '@mui/material/Button'
import Popover from '@mui/material/Popover'


export default function PercentPopover({anchorEl, open, onClose, value, onChange, onSubmit}) {
    return (
        <Popover
            onClose={onClose}
            anchorEl={anchorEl}
            open={open}
            anchorOrigin={{
                vertical: 'bottom',
                horizontal: 'left',
            }}
            transformOrigin={{
                vertical: 'top',
                horizontal: 'left',
            }}
        >
            <div style={{ overflow: 'hidden', padding: 10 }}>
                <NumberField
                    autoFocus
                    size={'small'}
                    value={value}
                    variant={'outlined'}
                    onChange={onChange}
                    color={'primary'}
                    label={'درصد'}
                />
                <Button
                    onClick={onSubmit}
                    variant={'contained'}
                    color={'primary'}
                    style={{ marginRight: 10 }}
                >تایید
                </Button>
            </div>
        </Popover>
    )
}