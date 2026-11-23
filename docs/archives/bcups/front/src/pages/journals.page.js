import React, { useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Tooltip } from '@mui/material'
import { deleteJournalById, getJournalsURL } from '../utils/urls'
import GeneralListPage, { LIST_COLUMN_TYPES } from '../components/shared/GeneralList'
import IconButton from '@mui/material/IconButton'
import HelpIcon from '@mui/icons-material/HelpOutline'
import Dialog from '@mui/material/Dialog'
import JournalDetail from '../components/JournalDetail'


const JournalsPage = () => {
    const {t} = useTranslation()
    const listRef = useRef()
    const [openJournalDetailModal, setOpenJournalDetailModal] = useState(null)

    const handleCloseDetail = () => setOpenJournalDetailModal(null)

    const handleCloseModalWhenDeleted = () => {
        handleCloseDetail()
        listRef.current.onReload()
    }

    return (
        <React.Fragment>
            <GeneralListPage
                ref={listRef}
                columns={[
                    {
                        key: "id",
                        label: t('journalId'),
                        width: 140,
                        sortable: true,
                        filterable: true,
                        type: LIST_COLUMN_TYPES.number
                    },
                    {
                        key: "seq",
                        label: t('journalSeq'),
                        sortable: true,
                        filterable: true,
                        width: 140,
                        type: LIST_COLUMN_TYPES.number
                    },
                    {
                        key: "datetime",
                        label: t('journal_date'),
                        width: 150,
                        type: LIST_COLUMN_TYPES.datetime,
                        labelType: 'datetime',
                    },
                    {
                        key: "created_at",
                        label: t('created_at'),
                        width: 150,
                        type: LIST_COLUMN_TYPES.datetime,
                        labelType: 'datetime',
                    },
                    {
                        key: "memo",
                        maxWidth: 300,
                        labelType: 'text',
                        filterable: true,
                        additionalComponent: (row) => {
                            if (row.type === 1) {
                                return (
                                    <Tooltip title={t("journal_list.opening_helper")} style={{position: 'absolute', left: 0, top: '0'}}>
                                        <IconButton size="small" color={'help'}>
                                            <HelpIcon />
                                        </IconButton>
                                    </Tooltip>
                                )
                            }
                        },
                        label: t('description'),
                        type: LIST_COLUMN_TYPES.text,
                    }
                ]}
                url={getJournalsURL()}
                operators={{
                    delete: {
                        onDeleteUrl:(row) =>  deleteJournalById(row.id),
                        onMessage: (item) => `شما قصد حذف سند ' ${item && item.memo} ' را دارید، آیا مطمئن هستید؟`,
                        onTitle: () => 'حذف سند'
                    },
                    edit: {
                        onRedirectUrl: (row) => {
                            if (row.type === 3) {
                                return(`/panel/create-journal/normal?id=${row.id}`)
                            } else if (row.type === 1) {
                                return(`/panel/create-journal/opening?id=${row.id}`)
                            }
                        }
                    },
                    detail: {
                        onRedirect: (row) => `/panel/detail-journal/${row.id}`
                    }
                }}
                onClickRow={(row) => setOpenJournalDetailModal(row) }
                hasPagination={true}
                label={"journals"}
            />

            <Dialog fullWidth={true} maxWidth={'lg'} open={Boolean(openJournalDetailModal)} onClose={handleCloseDetail}>
                <JournalDetail id={openJournalDetailModal && openJournalDetailModal.id} isModal={true} onDeleteSucceed={handleCloseModalWhenDeleted} />
            </Dialog>
        </React.Fragment>
    )
}


export default JournalsPage