import {
    getExtraAccountByTypeURL,
    getWarehousesURL,
    inventoryByIdURL,
    inventoryFindAllURL,
    inventoryTypesURL,
    generateInventoryJournalsURL,
} from '../utils/urls'
import GeneralListPage, { LIST_COLUMN_TYPES } from '../components/shared/GeneralList'
import ArrowDownwardIcon from '@mui/icons-material/ArrowDownward'
import ArrowUpwardIcon from '@mui/icons-material/ArrowUpward'
import { withStyles } from '../material/withStyles.compat'
import { Button } from '@mui/material'
import ActionDialog from '../components/modal/ActionDialog'
import useReq from '../utils/services/journals/useReq'
import useLoading from '../utils/hooks/useLoading'
import useEnv from '../utils/useEnv'
import { useSnackbar } from 'notistack'
import React, { useState } from 'react'


const StyledArrowUpward = withStyles((theme) => ({
    root: {
        color: theme.palette.secondary.main,
        borderRadius: '50%',
        position: 'absolute',
        right: '5px',
    },
}))((props) => <ArrowUpwardIcon {...props} fontSize={'small'}/>)

const StyledArrowDownward = withStyles((theme) => ({
    root: {
        color: theme.palette.primary.main,
        borderRadius: '50%',
        position: 'absolute',
        right: '5px',

    },
}))((props) => <ArrowDownwardIcon {...props} fontSize={'small'}/>)


const generateColumns = () => {
    return [
        {
            key: 'id',
            label: 'شناسه',
            width: '10%',
            sortable: true,
            type: LIST_COLUMN_TYPES.number,
            filterable: true,
            labelType: 'number',
        },
        {
            key: 'date_time',
            label: 'تاریخ',
            width: '10%',
            type: LIST_COLUMN_TYPES.datetime,
            filterable: true,
            labelType: 'datetime',
        },
        {
            key: 'person',
            label: 'شخص',
            width: '12%',
            filterable: true,
            filterKey: 'person_id',
            filterProps: {
                icon: null,
                responseMapper: 'data.data',
                getURL: getExtraAccountByTypeURL('person'),
                methods: {
                    group: i => i,
                    groupName: i => i.name,
                    groupKey: i => i.id,
                },
            },
            type: LIST_COLUMN_TYPES.searchable,
            format: (row, key) => row[key] && row[key].name,
            formatFilter: i => i.metaProperties.id,
            onFormatLabel: i => i && i.metaProperties.name,
        },
        {
            key: 'warehouse',
            label: 'انبار',
            width: '12%',
            filterable: true,
            filterKey: 'warehouse_id',
            filterProps: {
                icon: null,
                responseMapper: 'data.data',
                getURL: getWarehousesURL,
                methods: {
                    group: i => i,
                    groupName: i => i.name,
                    groupKey: i => i.id,
                },
            },
            type: LIST_COLUMN_TYPES.searchable,
            format: (row, key) => row[key] && row[key].name,
            formatFilter: i => i.metaProperties.id,
            onFormatLabel: i => i && i.metaProperties.name,
        },
        {
            key: 'sheet_type',
            label: 'نوع برگه',
            width: '12%',
            type: LIST_COLUMN_TYPES.searchable,
            format: (row, key) => row[key] && row[key].title,
            formatFilter: item => item.metaProperties.id,
            onFormatLabel: item => item && item.metaProperties.title,
            filterKey: 'sheet_type_id',
            filterable: true,
            filterProps: {
                getURL: inventoryTypesURL,
                responseMapper: 'data.data',
                methods: {
                    group: i => i,
                    groupKey: i => i.id,
                    groupName: i => i.title,
                },
            },
            additionalComponent: (row) => row['inventory_effect'] === 1 ?
                (
                    <StyledArrowDownward/>
                ) :
                (
                    <StyledArrowUpward/>
                ),
        },
        { key: 'description', label: 'شرح', maxWidth: '200px', type: LIST_COLUMN_TYPES.text, labelType: 'text' },
    ]
}


export default function InventoryListPage() {
    const { t, bookId } = useEnv()
    const [req] = useReq()
    const { enqueueSnackbar } = useSnackbar()
    const { loading, stopLoading, playLoading } = useLoading()
    const [confirm, setConfirm] = useState(false)
    const listRef = React.useRef()

    const handleGenerate = () => {
        playLoading()
        req(generateInventoryJournalsURL(bookId))
            .then((res) => {
                stopLoading()
                setConfirm(false)
                enqueueSnackbar((res.data && res.data.message) || t('inventory.generate-journals.success'), { variant: 'success' })
                listRef.current && listRef.current.onReload && listRef.current.onReload()
            })
            .catch(() => {
                stopLoading()
                setConfirm(false)
            })
    }

    return (
        <React.Fragment>
            <GeneralListPage
                ref={listRef}
                hasPagination={true}
                columns={generateColumns()}
                operators={{
                    delete: {
                        onDeleteUrl: object => inventoryByIdURL(object.id),
                        onMessage: (item) => `شما قصد حذف برگه انبار ' ${item && item.description} ' را دارید، آیا مطمئن هستید؟`,
                        onTitle: () => 'حذف برگه انبار',
                    },
                    edit: { onRedirectUrl: inventory => `inventory?id=${inventory.id}` },
                    pdf: { onUrl: inventory => inventoryByIdURL(inventory.id) },

                }}
                url={inventoryFindAllURL}
                label={'warehouse.inventories'}
                headerStartAdornment={(
                    <Button size="small" variant="outlined" color="primary" onClick={() => setConfirm(true)}>
                        {t('inventory.generate-journals.label')}
                    </Button>
                )}
            />
            <ActionDialog
                open={confirm}
                onClose={() => setConfirm(false)}
                onClick={handleGenerate}
                loading={loading}
                title={t('inventory.generate-journals.title')}
                content={t('inventory.generate-journals.confirm')}
                actions={{ close: t('inventory.generate-journals.cancel'), click: t('inventory.generate-journals.ok'), color: 'secondary' }}
            />
        </React.Fragment>
    )
}

