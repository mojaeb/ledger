const randomColor = () => {
    let color = '#'
    for (let i = 1; i<= 6; i++) {
        color += Math.floor((Math.random())* 16).toString(16)
    }
    return color
}

export default randomColor