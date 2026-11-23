const omitEmpty = (filterObjects) => {
    return Object.entries(filterObjects).reduce((acc, curr) => {
        if (curr[1]) {
            return {...acc, [curr[0]]: curr[1]}
        }
        return acc
    }, {})
}


export default omitEmpty