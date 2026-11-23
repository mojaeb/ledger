import React from 'react'
import Layout from '../components/Layout.component'
import JournalDetail from '../components/JournalDetail'


function DetailJournalPage(props) {
    const selectedId = props.match.params.id

    return (
        <Layout >
            <JournalDetail id={selectedId} isModal={false} />
        </Layout>
    )
}


export default DetailJournalPage
