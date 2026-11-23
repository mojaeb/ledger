import React from 'react'
import GeneralListPage, { LIST_COLUMN_TYPES } from '../components/shared/GeneralList'
import { journalTemplateByIdURL, searchJournalTemplatesURL } from '../utils/urls'
import useRedirect from '../utils/hooks/useRedirect'
import { useTranslation } from 'react-i18next'


function JournalTemplatesPage() {
    const redirect = useRedirect()
    const { t } = useTranslation()

    return (
        <GeneralListPage
            columns={[
                { key: 'id', label: t('journal-templates.list.id'), filterable: true, type: LIST_COLUMN_TYPES.number, width: 80 },
                { key: 'name', label: t('journal-templates.list.name'), filterable: true, type: LIST_COLUMN_TYPES.text },
                { key: 'title', label: t('journal-templates.list.title'), filterable: true, type: LIST_COLUMN_TYPES.text },
                { key: 'memo', label: t('journal-templates.list.memo'), filterable: true, type: LIST_COLUMN_TYPES.text },
                {
                    key: 'is_active',
                    label: t('journal-templates.list.status'),
                    format: (row) => row.is_active ? t('journal-templates.list.active') : t('journal-templates.list.inactive'),
                },
            ]}
            hasPagination={true}
            ignoreBookId={true}
            url={searchJournalTemplatesURL()}
            method={'post'}
            onAdd={() => redirect('/panel/journal-templates/create')}
            operators={{
                edit: {
                    onRedirectUrl: (row) => `/panel/journal-templates/create?id=${row.id}`,
                },
                delete: {
                    onDeleteUrl: (row) => journalTemplateByIdURL(row.id),
                    onMessage: (item) => t('journal-templates.delete.message').replace('%name%', item && (item.title || item.name)),
                    onTitle: () => t('journal-templates.delete.title'),
                },
                customs: [
                    {
                        label: t('journal-templates.list.create-journal'),
                        onClick: (row) => redirect(`/panel/create-journal-from-template?name=${encodeURIComponent(row.name)}`),
                    },
                ],
            }}
            label={'journal-templates'}
        />
    )
}

export default JournalTemplatesPage
