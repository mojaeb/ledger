import React, { useContext, useEffect, useState } from 'react'
import { Button, Breadcrumbs, CircularProgress, Chip, useTheme } from '@mui/material'
import { withStyles } from '../material/withStyles.compat'
import NavigateBefore from '@mui/icons-material/NavigateBefore'
import useEnv from '../utils/useEnv'
import StyledChip from './StyledChip'

export const useBreadCrumb = () => {
    const [currentLevel, setCurrentLevel] = useState(0);
    const [currentId, setCurrentId] = useState(null);
    const [stack, setStack] = useState([]);
    const [id, setId] = useState(null)
    const [loading, setLoading] = useState({ list: false, router: false });

    const [searchWithDropDown, setSearchWithDropDown] = useState(false);
    const limitLevel = 3;

    const onClickRow = (item) => {
        if (searchWithDropDown && currentLevel) {
            if (currentLevel === limitLevel) {
                return setStack([
                    {level: 0, disable: true},
                    {level: 1 , disable: true},
                    {level: 2, disable: true},
                    {...item, level: 3},
                ])
            }
            return setCurrentId(item['account_id']);
        }

        const hasBeenAdded = stack.find((s) => s.level === currentLevel);
        setCurrentId(item['account_id'])
        if (!hasBeenAdded) {
            setStack([...stack, { ...item, level: currentLevel }]);
        } else {
            setStack([
                ...stack.map((s) => {
                    if (s.level === currentLevel) {
                        return { ...item, level: currentLevel };
                    }
                    return s;
                })
            ]);
        }
    };
    const nextLevel = () => {
        if (currentLevel !== limitLevel && !loading.router) {
            setCurrentLevel(prevState => {
                setId(currentId)
                return prevState + 1
            });
            setSearchWithDropDown(false);
        }
    };

    const onClickRoute = (selected) => {

        if (selected.level !== currentLevel) {
            setSearchWithDropDown(false)

            setCurrentLevel(() => {
                if (selected.level !== 0) {
                    setCurrentId(stack[selected.level - 1]['account_id'])
                    setId(stack[selected.level - 1]['account_id'])
                }
                return selected.level;
            });
            setStack(stack.filter((item) => item.level <= selected.level - 1));
        }
    };

    const handleChangeDropDown = (value) => {
        const selectedLevel = parseInt(value);
        if (value !== "no") {
            setSearchWithDropDown(true);
            setCurrentId(null);
            setStack([]);
            setCurrentLevel(selectedLevel);
        }
    };

    return {
        onChangeDropDown: handleChangeDropDown,
        onRouteClick: onClickRoute,
        onNextRoute: nextLevel,
        onRowClick: onClickRow,
        /////////////////////
        targetId: id,
        currentLevel,
        setCurrentLevel,
        currentId,
        setCurrentId,
        stack,
        setStack,
        limitLevel,
        loading,
        setLoading,
        searchWithDropDown,
        setSearchWithDropDown
    };
};

export const BreadCrumbContext = React.createContext();


//
// const StyledBreadcrumb = withStyles((theme) => ({
//     root: {
//         backgroundColor:theme.palette.mode === 'dark' ? theme.palette.grey[500] :  theme.palette.grey[200],
//         height: theme.spacing(3),
//         color: theme.palette.mode === 'dark' ? theme.palette.grey['900']: theme.palette.grey[700],
//         fontWeight: theme.typography.fontWeightRegular,
//         '&:hover, &:focus': {
//             backgroundColor: theme.palette.mode === 'dark' ? theme.palette.grey[400] : theme.palette.lightPrimary,
//         },
//     },
//     deleteIcon: {
//         color: theme.palette.mode === 'dark' ? theme.palette.grey['900']:theme.palette.grey[400],
//         margin: theme.direction === "rtl" ? '0 -6px 0 5px' : '0 5px 0 -6px'
//     }
// }))(Chip);



export const ButtonRoute = ({label, disabled, onClick,clickable, onNext, primaryColor, loading, isNext, waited}) => {
    const activeColor = {backgroundColor: primaryColor.main, color: '#fff'}
    return (
        <StyledChip
            disabled={disabled}
            style={waited ? activeColor : null}
            label={label}
            deleteIcon={loading ? <CircularProgress size={10} /> : isNext ? <NavigateBefore /> : null}
            onDelete={isNext ?  onNext : null}
            onClick={isNext ?  onNext : clickable ? onClick: clickable}
        />
    )
};


export const HeaderBreadcrumbs = () => {
    const {palette: {primary}} = useTheme()
    const {
        loading,
        stack,
        onRouteClick,
        onNextRoute,
        currentLevel,
        limitLevel
    } = useContext(BreadCrumbContext);
    const {t} = useEnv()
    const isLastSelected = Boolean(stack.find((s) => s.level === currentLevel));
    return (
        <Breadcrumbs>
                {stack.map((s, index) => {
                    return (
                        <ButtonRoute
                            clickable={true}
                            key={index}
                            primaryColor={primary}
                            onClick={() => onRouteClick(s)}
                            isNext={false}
                            label={s['disable'] ? t(`breadcrumb.level_${s['level']}`) : `${s['account_code'] || s['code']}: ${s['account_name']}`}
                            waited={isLastSelected && index === stack.length - 1}
                            loading={loading.router}
                            disabled={Boolean(s['disable'])}
                        />

                    );
                })}
                {!isLastSelected
                    ? (
                        <ButtonRoute
                            clickable={false}
                            isNext={false}
                            waited={true}
                            label={t(`breadcrumb.level_${currentLevel}`)}
                            primaryColor={primary}
                            loading={loading.router}/>
                    )
                    : null}
                {stack.length && currentLevel !== limitLevel && isLastSelected ? (
                    <ButtonRoute
                        onNext={onNextRoute}
                        label={t("breadcrumb.next")}
                        isNext={true}
                        primaryColor={primary}
                        loading={loading.router}/>
                ) : null}

        </Breadcrumbs>
    )
}

