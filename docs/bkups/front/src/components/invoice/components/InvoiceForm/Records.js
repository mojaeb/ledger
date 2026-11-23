import React from 'react'
import { generateRowValues } from '../../commons/generateRowValues'
import TableRow from '@mui/material/TableRow'
import TableCell from '@mui/material/TableCell'
import TableBody from '@mui/material/TableBody'
import InvoiceNumberField from '../InputFields/InvoiceNumberField'
import InvoiceProductField from '../InputFields/InvoiceProductField'
import InvoiceAmountField from '../InputFields/InvoiceAmountField'
import InvoiceDeleteButton from '../InputFields/InvoiceDeleteButton'
import { makeStyles } from 'tss-react/mui'
import { alpha } from '@mui/material'
import PriceField from '../../../InputFields/PriceField'
import ThousandSeparate from '../../../../utils/thousandSeparate'
import { useAdornmentStyles } from '../../../InputFields/AdornmentLabel'


const useStyles = makeStyles()(theme => ({
    numberOfRowLabel: {
        padding: '5px 10px',
        display: 'inline-block',
        backgroundColor: alpha(theme.palette.primary.main, 0.1),
        borderRadius: theme.shape.borderRadius + 2,
        textAlign: 'center',
        color: theme.palette.primary.main,
    },
    taxAmount: {
        paddingLeft: 4,
        paddingRight: 4,
    },
    //TODO fix this hardcod style like the material text field
    likeInputField: {
        border: theme.palette.mode === "dark" ? "1px solid rgb(255 255 255 / 25%)": "1px solid rgba(224, 224, 224, 1)",
        padding: 3,
        display: 'flex',
        flexDirection: 'row',
        justifyContent: 'space-between',
        alignItems: 'center',
        borderRadius: theme.shape.borderRadius,
    }

}))


export default function Records(
    {
        form,
        onRemove,
        onFilterProduct,
        onChangeProduct,
        onChangeText,
        onOpenPercentPopover,
        onOpenUnitMenu,
        onChangeQuantity,
        onChangeDiscount,
        onAddNewProduct,
    }) {
    const { classes } = useStyles()
    const adornmentStyles = useAdornmentStyles()
    return (
        <TableBody>
            {form.records.map((r, rowIndex) => {
                const hasProduct = Boolean(r.product)
                const { tax, discountPercent, totalAmount, price, selectedUnit, taxAmount } = generateRowValues(r)
                return (
                    <TableRow key={rowIndex}>
                        <TableCell
                            align={'center'}
                            style={{ padding: 5 }}
                        >
                            <div className={classes.numberOfRowLabel}>{rowIndex + 1}</div>
                        </TableCell>
                        <TableCell style={{ padding: 5 }}>
                            <InvoiceProductField
                                value={r['product']}
                                onChange={onChangeProduct(rowIndex)}
                                onAddNew={() => onAddNewProduct(rowIndex)}
                                onFilter={() => onFilterProduct({ index: rowIndex })}
                            />
                        </TableCell>
                        <TableCell style={{ padding: 5 }}>
                            <InvoiceNumberField
                                value={r['quantity']}
                                readonly={!hasProduct}
                                rowInfos={{ row: r, index: rowIndex }}
                                onChange={onChangeQuantity(rowIndex, 'quantity', hasProduct)}
                                onOpenUnitPriceMenu={onOpenUnitMenu}
                                unit={selectedUnit}
                            />
                        </TableCell>
                        <TableCell style={{ padding: 5 }}>
                            <InvoiceAmountField
                                tabIndex={-1}
                                readonly={!hasProduct}
                                value={r.amount}
                                onChange={onChangeText(rowIndex, 'amount', hasProduct)}
                            />
                        </TableCell>
                        <TableCell style={{ padding: 5 }}>
                            <InvoiceAmountField
                                value={r['discount']}
                                readonly={!hasProduct}
                                onChange={onChangeDiscount(rowIndex, 'discount')}
                                onClickAdornmentDropDown={onOpenPercentPopover(r, rowIndex, price)}
                                adornmentValue={`%${discountPercent}`}
                                adornmentButtonProps={{
                                    disabled: !Boolean(r.product),
                                }}
                            />
                        </TableCell>
                        <TableCell style={{ padding: 5 }}>
                            <div className={classes.likeInputField}>
                                <ThousandSeparate className={classes.taxAmount}>{taxAmount}</ThousandSeparate>
                                <div className={adornmentStyles.endAdornmentLabel}>
                                    %{tax}
                                </div>
                            </div>
                        </TableCell>
                        <TableCell style={{ padding: 5 }}>
                            <InvoiceAmountField
                                tabIndex={-1}
                                value={totalAmount || '0'}
                                readonly
                            />
                        </TableCell>
                        <TableCell style={{ padding: 5 }}>
                            <InvoiceDeleteButton
                                onDelete={() => onRemove(rowIndex)}
                            />
                        </TableCell>
                    </TableRow>
                )
            })}
        </TableBody>
    )
}