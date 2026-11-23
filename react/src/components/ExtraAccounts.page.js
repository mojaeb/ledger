import React, { useEffect, useRef, useState } from 'react'
import useReq from '../utils/services/journals/useReq'
import { getExtraAccountById, getExtraAccountsByTypeId, getExtraAccountTypes, createExtraAccountsByExcelURL } from '../utils/urls'
import useLoading from '../utils/hooks/useLoading'
import DetailExtraAccountDialog from './DetailExtraAccountDialog'
import GeneralList, { LIST_COLUMN_TYPES } from './shared/GeneralList'
import CreateExtraAccountDialog from './modal/createExtraAccount'
import ExcelImportButton from './shared/ExcelImportButton'
import PersonDetailsDialog from './PersonDetailsDialog'
import { useTranslation } from 'react-i18next'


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
    const selectedType = tabs.find(i => i.id === selectedTab)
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
                return [...INITIAL_COLUMN_STATE, ...newColumns]
            })
        } else {
            setColumnState(INITIAL_COLUMN_STATE)
        }
    }

    const handleSuccessCreate = () => {
        if (listRef) {
            listRef.current.onReload()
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
                    <ExcelImportButton
                        disabled={!selectedType}
                        url={selectedType ? createExtraAccountsByExcelURL(selectedType.typeKey || selectedType.key) : ''}
                        fieldName="accountsFile"
                        label={t('excel-import.extra-accounts.label')}
                        helper={t('excel-import.extra-accounts.helper')}
                        onSuccess={handleSuccessCreate}
                    />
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

