


const amountToPercentDiscount = ({amount, percent, quantity}) => {
    return ~~((amount * quantity) * (percent / 100))
}


export default amountToPercentDiscount