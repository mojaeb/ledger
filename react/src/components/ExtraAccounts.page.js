import React, { useEffect, useRef, useState } from 'react'
import useReq from '../utils/services/journals/useReq'
import { getExtraAccountById, getExtraAccountsByTypeId, getExtraAccountTypes, createExtraAccountsByExcelURL } from '../utils/urls'
import useLoading from '../utils/hooks/useLoading'
import DetailExtraAccountDialog from './DetailExtraAccountDialog'
import GeneralList, { LIST_COLUMN_TYPES } from './shared/GeneralList'
import { FILTER_DRAWER_ITEM_TYPES } from './shared/FilterDrawer'
import CreateExtraAccountDialog from './modal/createExtraAccount'
import ExcelImportButton from './shared/ExcelImportButton'
import PersonDetailsDialog from './PersonDetailsDialog'
import { useTranslation } from 'react-i18next'
import { Button, Stack } from '@mui/material'
import axios from 'axios'
import { useSnackbar } from 'notistack'
import useEnv from '../utils/useEnv'


const INITIAL_COLUMN_STATE = [
    {
        label: 'کد',
        filterable: true,
        key: 'code',
        type: LIST_COLUMN_TYPES.number,
        labelType: 'text',
        minWidth: 50,
        width: 50,
        sortable: true,
        filterProps: {
            icon: null,
        },
    },
    {
        sortable: true,
        defaultSort: 'asc',
        label: 'نام',
        filterable: true,
        type: LIST_COLUMN_TYPES.text,
        filterProps: {
            icon: null,
        },
        minWidth: 200,
        labelType: 'text',
        key: 'name',
    },
]


export default function ExtraAccount() {
    const [columnState, setColumnState] = useState(INITIAL_COLUMN_STATE)
    const [tabs, setTabs] = useState([])
    const listRef = useRef()
    const [openDetailDialog, setOpenDetailDialog] = useState(null)
    const [selectedTab, setSelectedTab] = useState(null)
    const [extraAccountTypeFilter, setExtraAccountTypeFilter] = useState(null)
    const { loading, stopLoading, playLoading } = useLoading()
    const [openCreateDialog, setOpenCreateDialog] = useState(false)
    const [personDetailsID, setPersonDetailsID] = useState(null)
    const [req] = useReq()
    const { t } = useTranslation()
    const { token, tenantId, zoneAddress } = useEnv()
    const { enqueueSnackbar } = useSnackbar()
    const [exporting, setExporting] = useState(false)
    const [personGroups, setPersonGroups] = useState([])
    const selectedType = tabs.find(i => i.id === selectedTab)

    useEffect(() => {
        if (selectedType?.typeKey !== 'person') return
        req('person-groups', 'get')
            .then(response => {
                setPersonGroups(response.data || [])
                listRef.current?.onReload()
            })
            .catch(() => setPersonGroups([]))
    }, [selectedType?.typeKey])
    useEffect(() => {
        playLoading()
        req(getExtraAccountTypes)
            .then(res => {
                stopLoading()
                const tabItems = res.data.data.map(t => {
                    return ({
                        ...t,
                        typeKey: t.key,
                        name: t.name,
                        key: t.id,
                    })
                })
                setSelectedTab(tabItems.length && tabItems[0].key)
                setTabs(tabItems)
            })
    }, [])

    useEffect(() => {
        if (selectedTab) {
            setExtraAccountTypeFilter({ operator: 'eq', fieldName: 'extra_account_type_id', value: selectedTab })
        }
    }, [selectedTab])

    const handleSetTab = () => {
        const selectedTabObject = tabs.find(i => i.id === selectedTab)
        const metaProperties = selectedTabObject && selectedTabObject.meta_properties
        const generateRowMeta = (row, key, values=[]) => {
            if (row && row.meta[key] && values !== undefined && values.length ) {
                return values.reduce((acc, curr) => {
                    if (curr.value === row.meta[key]) {
                        acc = curr.display
                    }
                    return acc
                }, '')
            }
            return row.meta[key]
        }
        if (metaProperties) {
            setColumnState(() => {
                const newColumns = metaProperties.map((mp) => ({
                    label: mp.title,
                    filterable: true,
                    type: LIST_COLUMN_TYPES.text,
                    minWidth: 280,
                    maxWidth: 280,
                    width: 280,
                    labelType: 'text',
                    filterProps: {
                        icon: null,
                        ...mp.values ? { type: mp.input_type, items: mp.values } : null,
                    },
                    key: 'meta.' + mp.key,
                    filterOperator: (mp.input_type === "string" || mp.input_type === "text") ? "cn" : 'eq',
                    format: (row) => row['meta'] && generateRowMeta(row, mp.key, mp.values),
                }))
                const personGroupColumn = selectedTabObject?.typeKey === 'person' ? [{
                    label: t('person-groups.title'),
                    filterable: true,
                    key: 'person_group_id',
                    type: LIST_COLUMN_TYPES.dropdown,
                    filterOperator: 'eq',
                    filterProps: {
                        type: FILTER_DRAWER_ITEM_TYPES.dropdown,
                        icon: null,
                        items: personGroups.map(group => ({ display: group.name, value: String(group.id) })),
                    },
                    format: row => {
                        const group = personGroups.find(item => String(item.id) === String(row.person_group_id))
                        return group ? group.name : ''
                    },
                }] : []
                return [...INITIAL_COLUMN_STATE, ...personGroupColumn, ...newColumns]
            })
        } else {
            const personGroupColumn = selectedTabObject?.typeKey === 'person' ? [{
                label: t('person-groups.title'),
                filterable: true,
                key: 'person_group_id',
                type: LIST_COLUMN_TYPES.dropdown,
                filterOperator: 'eq',
                filterProps: {
                    type: FILTER_DRAWER_ITEM_TYPES.dropdown,
                    icon: null,
                    items: personGroups.map(group => ({ display: group.name, value: String(group.id) })),
                },
                format: row => {
                    const group = personGroups.find(item => String(item.id) === String(row.person_group_id))
                    return group ? group.name : ''
                },
            }] : []
            setColumnState([...INITIAL_COLUMN_STATE, ...personGroupColumn])
        }
    }

    const handleSuccessCreate = () => {
        if (listRef) {
            listRef.current.onReload()
        }
    }

    const exportPeople = async () => {
        setExporting(true)
        try {
            const { data } = await axios.post(`${zoneAddress}/v1/${getExtraAccountsByTypeId}?output=excel`, {
                filters: [{ operator: 'eq', fieldName: 'extra_account_type_id', value: selectedType.id }],
            }, {
                headers: { Authorization: `Bearer ${token}`, 'X-TenantID': tenantId },
                responseType: 'blob',
            })
            const url = URL.createObjectURL(data)
            const link = document.createElement('a')
            link.href = url
            link.download = 'persons.xlsx'
            link.click()
            setTimeout(() => URL.revokeObjectURL(url), 1000)
        } catch {
            enqueueSnackbar('دریافت فایل اکسل اشخاص ناموفق بود', { variant: 'error' })
        } finally {
            setExporting(false)
        }
    }

    const handleDeleteExtraAccount = () => {
        if (openDetailDialog) {
            playLoading()
            req(getExtraAccountById(openDetailDialog.id), 'delete')
                .then(() => {
                    stopLoading()
                    handleSuccessCreate()
                })
                .catch(() => stopLoading())
        }
    }

    return (
        <React.Fragment>
            <GeneralList
                label={'extra-accounts'}
                url={getExtraAccountsByTypeId}
                hasFilter={true}
                ref={listRef}
                loading={loading}
                enabledRequest={extraAccountTypeFilter}
                columns={columnState}
                tabs={tabs}
                optionalFilters={[extraAccountTypeFilter]}
                onChangeTab={(key) => setSelectedTab(key)}
                selectedTab={selectedTab}
                onGetSuccess={handleSetTab}
                onClickRow={setOpenDetailDialog}
                onAdd={() => setOpenCreateDialog(true)}
                headerStartAdornment={(
                    <Stack direction="row" spacing={1}>
                        <ExcelImportButton
                            key={selectedType?.id}
                            preview={selectedType?.typeKey === 'person'}
                            disabled={!selectedType}
                            url={selectedType ? createExtraAccountsByExcelURL(selectedType.typeKey || selectedType.key) : ''}
                            fieldName="accountsFile"
                            label={t('excel-import.extra-accounts.label')}
                            helper={t('excel-import.extra-accounts.helper')}
                            onSuccess={handleSuccessCreate}
                        />
                        {selectedType?.typeKey === 'person' && (
                            <Button size="small" variant="outlined" disabled={exporting} onClick={exportPeople}>خروجی اکسل اشخاص</Button>
                        )}
                    </Stack>
                )}
                operators={null}
                hasPagination
                ignoreBookId={true}

            />
            <CreateExtraAccountDialog
                onClose={() => setOpenCreateDialog(false)}
                open={openCreateDialog}
                onSuccess={handleSuccessCreate}
            />
            <DetailExtraAccountDialog
                data={openDetailDialog}
                onClose={() => setOpenDetailDialog(false)}
                open={Boolean(openDetailDialog)}
                onSuccessEdit={handleSuccessCreate}
                onDelete={handleDeleteExtraAccount}
                isPerson={selectedType?.typeKey === 'person'}
                onPersonDetails={id => { setPersonDetailsID(id); setOpenDetailDialog(false) }}
            />
            <PersonDetailsDialog
                open={Boolean(personDetailsID)}
                personID={personDetailsID}
                onClose={() => setPersonDetailsID(null)}
            />
        </React.Fragment>
    )
}

