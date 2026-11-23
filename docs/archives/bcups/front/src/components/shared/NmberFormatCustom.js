import NumberFormat from 'react-number-format';
import React from 'react'

export function addCommas(nStr){
    nStr += '';
    let x = nStr.split('.');
    let x1 = x[0];
    let x2 = x.length > 1 ? '.' + x[1] : '';
    let rgx = /(\d+)(\d{3})/;
    while (rgx.test(x1)) {
        x1 = x1.replace(rgx, `$1,$2`);
    }
    return x1 + x2;
}


export default function NumberFormatCustom(props) {
    const { inputRef, onChange, ...other } = props;
    return (
        <NumberFormat
            {...other}
            getInputRef={inputRef}
            onValueChange={(values) => {
                onChange({
                    target: {
                        name: props.name,
                        value: values.value,
                    },
                });
            }}
            allowLeadingZeros={true}
            thousandSeparator
            isNumericString
        />
    );
}

export function NumberFormatInputComponent(props) {
    const { inputRef, onChange, ...other } = props;
    return (
        <NumberFormat
            {...other}
            getInputRef={inputRef}
            onValueChange={(values) => {
                onChange({
                    target: {
                        name: props.name,
                        value: values.value,
                    },
                });
            }}
            allowLeadingZeros={true}
            isNumericString
        />
    );
}

export const NumericFormatter = (props) => {
    const { inputRef, format, splitFormat, onChange, ...other} = props;
    return (
        <NumberFormat
            {...other}
            getInputRef={inputRef}
            onValueChange={(values) => {
                onChange({
                    target: {
                        name: props.name,
                        value: values.value,
                    },
                });
            }}
            mask="_"
            allowEmptyFormatting
            allowLeadingZeros={true}
            format={splitFormat ? splitFormat : format}
            isNumericString
        />
    )
}
NumericFormatter.defaultProps = {
    format: "# # #"
}



export const FourNumberFormat = (props) => {
    const format = '# # # #'
    return <NumericFormatter {...props} format={format} />;
}