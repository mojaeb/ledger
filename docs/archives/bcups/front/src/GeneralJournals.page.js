import React from 'react'
import ReportTableComponent from './components/ReportTable'
import useRouteName from './utils/hooks/useRouteName'

function GeneralJournalsPage() {
    useRouteName({route: "general-journal", translation: true})

    return (
        <ReportTableComponent reportType={"general-journal"}/>
    )
}

export default GeneralJournalsPage