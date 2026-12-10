import React, { useEffect, useState } from 'react'
import StyledChip from '../StyledChip'


/**
 *
 * @param {!Array<Object>} items
 * @returns {*}
 *     items: [
 *        {
 *          prefix:   {!string},
 *          value:    {!string},
 *          hidden:  {!Boolean},
 *          onDelete: {!function}
 *        }
 *    ]
 */

function FilterChips({items, onFilter}) {
    // handle async delete and dispatch filter function when updated
    //TODO in this case has some complexity: most refactoring in next time
    const [reloadStatus, setReloadStatus] = useState(null)

    useEffect(() => {
        if (reloadStatus) {
            if (onFilter) {
                onFilter()
            }
            setReloadStatus(null)
        }
    }, [items])
    useEffect(() => {
        if (reloadStatus) {
            items[reloadStatus.index].onDelete()
        }
    }, [reloadStatus])
    const handleDeleteAndReload = (index) => {
        setReloadStatus({ index })
    }

    return (
        <div style={{display: 'flex', flexDirection: 'row', alignItems: 'center'}}>
            {items.map((item, index) => {
                if (!item.hidden) {
                    return (
                        <div key={index} style={{ margin: 5 }}>
                            <StyledChip
                                key={index}
                                size="small"
                                color={'primary'}
                                label={`${item.prefix}: ${item.value}`}
                                onDelete={() => handleDeleteAndReload(index)}
                            />
                        </div>
                    )
                }
                return null
            })}
        </div>
    )
}
FilterChips.defaultProps = {
    items: []
}


export default FilterChips
