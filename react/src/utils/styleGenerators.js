

export const makeStyleWithToolbarHeight = (origin,defaultKey, newKey, calc=null) => {
    return Object.keys(origin).reduce((acc, curr) => {
        if (curr === defaultKey){
            acc[newKey] = calc ? calc(origin[curr]) : origin[curr];
            return acc
        }  else {
            acc[curr] = {
                [newKey]: calc ? calc(origin[curr][defaultKey]) : origin[curr][defaultKey]
            }
            return acc
        }
    }, {})

// console.log(o)
// console.log(o)
}