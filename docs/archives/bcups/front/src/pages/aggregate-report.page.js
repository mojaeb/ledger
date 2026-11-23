import React from 'react'
import { getAggregateReportURL } from '../utils/urls'
import GeneralListPage from '../components/shared/GeneralList'
import generateAggregateReportListProps from '../components/lists/listProps/aggrigate-report-list-props'


export default function AggregateReportPage() {
    return (
        <GeneralListPage
            queryParamFilter
            hasPdf
            method={'get'}
            hasPagination={true}
            url={getAggregateReportURL()}
            label={'warehouse.accumulative'}
            columns={generateAggregateReportListProps()}
        />
    )
}
