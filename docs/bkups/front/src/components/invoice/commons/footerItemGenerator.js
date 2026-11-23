



const footerItemsGenerator = (totalAmount, totalTaxes, totalDiscount) => [
    { key: 'جمع مبالغ کل', value: totalAmount },
    { key: 'جمع مالیات', value: totalTaxes },
    { key: 'جمع تخفیف', value: totalDiscount || 0 },
]


export default footerItemsGenerator