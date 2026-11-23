import { useState } from 'react'

const initialFormStateTabParams = {
    state: null,
    setState: null,
    initialState: null,
    reset: null,
    resetOtherThan: null,
}
const INITIAL_CONFIGS = {
    resetOtherThan: null
}

const useSaleInvoiceTabState = (formState = initialFormStateTabParams, configs = INITIAL_CONFIGS) => {
    // state was last state
    const INITIAL_TAB = {
        title: 'فاکتور فروش',
        key: 1,
        selected: true,
        context: formState.initialState,
    }

    const [tabs, setTabs] = useState([INITIAL_TAB])

    const handleAddTab = async () => {
        await setTabs(prevTabs => {
            const selectedIndex = prevTabs.findIndex(i => i.selected)
            prevTabs[selectedIndex] = {...prevTabs[selectedIndex], context: formState.state}
            if (configs.resetOtherThan) {
                formState.resetOtherThan(configs.resetOtherThan)
            } else {
                formState.reset()
            }
            return [
                ...prevTabs.map(i => ({ ...i, selected: false })),
                { ...INITIAL_TAB, key: (+new Date()) },
            ]
        })
    }
    const handleRemoveTab = async (i) => {
        if (tabs.length - 1) {
            await setTabs(prevItems => {
                let filteredItems = [...prevItems.filter(t => t.key !== i.key)]
                if (i.selected) {
                    formState.setState(filteredItems[filteredItems.length - 1].context)
                    filteredItems[filteredItems.length - 1] = {
                        ...filteredItems[filteredItems.length - 1],
                        selected: true,
                    }
                }
                return filteredItems
            })
        } else {
            if (configs.resetOtherThan) {
                formState.resetOtherThan(configs.resetOtherThan)
            } else {
                formState.reset()
            }
            await setTabs(prevTabs => {
                return [
                    ...prevTabs
                        .filter(t => t.key !== i.key)
                        .map(i => ({ ...i, selected: false })),
                    { ...INITIAL_TAB, key: (+new Date()) },
                ]
            })
        }
    }

    const handleRemoveSelectedTab = () => {
        handleRemoveTab( tabs.find(t => t.selected))
    }

    const handleSelectTab = async i => {
        await setTabs(prevTabs => {
            const currentSelected = prevTabs.findIndex(t => t.selected)
            formState.setState(prevFormState => {
                prevTabs[currentSelected].context = prevFormState
                return i.context
            })
            return [...prevTabs.map((e) => {
                if (e.key === i.key) {
                    return { ...e, selected: true }
                } else {
                    return { ...e, selected: false }
                }
            })]
        })
    }
    return {
        tabs: tabs,
        onAddTab: handleAddTab,
        onRemoveTab: handleRemoveTab,
        onSelectTab: handleSelectTab,
        onRemoveSelectedTab: handleRemoveSelectedTab,
    }
}



export default useSaleInvoiceTabState