import React from 'react'
import ReportTableComponent from '../components/ReportTable'
import useRouteName from '../utils/hooks/useRouteName'

function TurnoverPage(props) {
    //TODO refactor this turnover section
    useRouteName({route: "turnover", translation: true})
    return (
        <ReportTableComponent reportType={"turnover"}/>
    )
}

export default TurnoverPage