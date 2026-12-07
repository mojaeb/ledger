import React from 'react'
import PropTypes from 'prop-types'
import SvgIcon from '@mui/material/SvgIcon'
import { alpha, styled } from '@mui/material/styles'
import { makeStyles } from 'tss-react/mui'
import { SimpleTreeView } from '@mui/x-tree-view/SimpleTreeView'
import { TreeItem, treeItemClasses } from '@mui/x-tree-view/TreeItem'
import Collapse from '@mui/material/Collapse'
import { IconButton } from '@mui/material'
import AddCircleOutlineIcon from '@mui/icons-material/AddCircleOutline'
import CircularProgress from '@mui/material/CircularProgress'
import DeleteIcon from '@mui/icons-material/Delete'
import EditIcon from '@mui/icons-material/Edit'
import FileCopyIcon from '@mui/icons-material/FileCopy'
import { useSpring, animated } from 'react-spring'


function MinusSquare(props) {
    return (
        <SvgIcon fontSize="inherit" style={{ width: 18, height: 18 }} {...props}>
            <path d="M22.047 22.074v0 0-20.147 0h-20.12v0 20.147 0h20.12zM22.047 24h-20.12q-.803 0-1.365-.562t-.562-1.365v-20.147q0-.776.562-1.351t1.365-.575h20.147q.776 0 1.351.575t.575 1.351v20.147q0 .803-.575 1.365t-1.378.562v0zM17.873 11.023h-11.826q-.375 0-.669.281t-.294.682v0q0 .401.294 .682t.669.281h11.826q.375 0 .669-.281t.294-.682v0q0-.401-.294-.682t-.669-.281z" />
        </SvgIcon>
    )
}

function PlusSquare(props) {
    return (
        <SvgIcon fontSize="inherit" style={{ width: 18, height: 18 }} {...props}>
            <path d="M22.047 22.074v0 0-20.147 0h-20.12v0 20.147 0h20.12zM22.047 24h-20.12q-.803 0-1.365-.562t-.562-1.365v-20.147q0-.776.562-1.351t1.365-.575h20.147q.776 0 1.351.575t.575 1.351v20.147q0 .803-.575 1.365t-1.378.562v0zM17.873 12.977h-4.923v4.896q0 .401-.281.682t-.682.281v0q-.375 0-.669-.281t-.294-.682v-4.896h-4.923q-.401 0-.682-.294t-.281-.669v0q0-.401.281-.682t.682-.281h4.923v-4.896q0-.401.294-.682t.669-.281v0q.401 0 .682.281t.281.682v4.896h4.923q.401 0 .682.281t.281.682v0q0 .375-.281.669t-.682.294z" />
        </SvgIcon>
    )
}

function CloseSquare(props) {
    return (
        <SvgIcon className="close" fontSize="inherit" style={{ width: 18, height: 18 }} {...props}>
            <path d="M17.485 17.512q-.281.281-.682.281t-.696-.268l-4.12-4.147-4.12 4.147q-.294.268-.696.268t-.682-.281-.281-.682.294-.669l4.12-4.147-4.12-4.147q-.294-.268-.294-.669t.281-.682.682-.281.696 .268l4.12 4.147 4.12-4.147q.294-.268.696-.268t.682.281 .281.669-.294.682l-4.12 4.147 4.12 4.147q.294.268 .294.669t-.281.682zM22.047 22.074v0 0-20.147 0h-20.12v0 20.147 0h20.12zM22.047 24h-20.12q-.803 0-1.365-.562t-.562-1.365v-20.147q0-.776.562-1.351t1.365-.575h20.147q.776 0 1.351.575t.575 1.351v20.147q0 .803-.575 1.365t-1.378.562v0z" />
        </SvgIcon>
    )
}

function TransitionComponent(props) {
    const style = useSpring({
        from: { opacity: 0, transform: 'translate3d(20px,0,0)' },
        to: { opacity: props.in ? 1 : 0, transform: `translate3d(${props.in ? 0 : 20}px,0,0)` },
    })

    return (
        <animated.div style={style}>
            <Collapse {...props} />
        </animated.div>
    )
}

TransitionComponent.propTypes = {
    in: PropTypes.bool,
}

const StyledTreeItem = styled(TreeItem)(({ theme }) => ({
    [`& .${treeItemClasses.content}`]: {
        padding: 10,
        borderRadius: 0,
        '& #tree-icon-button': {
            opacity: 0,
        },
        '&:hover #tree-icon-button': {
            opacity: 1,
        },
    },
    [`& .${treeItemClasses.iconContainer}`]: {
        padding: 10,
        color: theme.palette.primary.main,
        '& .close': {
            opacity: 0.3,
        },
    },
    [`& .${treeItemClasses.groupTransition}`]: {
        marginLeft: 7,
        paddingLeft: 18,
        borderLeft: `2px dashed ${alpha(theme.palette.text.primary, 0.4)}`,
    },
}))

const useStyles = makeStyles()({
    root: {
        flexGrow: 1,
    },
})

const Item = ({ children, label, isLoading, onAdd, onClick, itemId, node, onDelete, onEdit, onClone, onClickNode }) => {
    const handleAdd = (e) => {
        e.preventDefault()
        onAdd(node)
    }
    const handleDelete = (e) => {
        e.preventDefault()
        onDelete(node)
    }
    const handleEdit = (e) => {
        e.preventDefault()
        onEdit(node)
    }
    const handleClone = (e) => {
        e.preventDefault()
        e.stopPropagation()
        onClone && onClone(node)
    }
    return (
        <StyledTreeItem
            itemId={String(itemId)}
            onClick={onClickNode(node)}
            slots={{ groupTransition: TransitionComponent }}
            label={
                <div style={{ display: 'flex', position: 'relative', flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between' }}>
                    <div style={{ flex: 1 }} onClick={onClick}>{label}</div>
                    <div id="tree-icon-button" style={{ position: 'absolute', left: 20, display: 'flex', alignItems: 'center' }}>
                        {isLoading ? (
                            <CircularProgress size={20} color={'primary'}/>
                        ) : (
                            <div style={{ display: 'flex', flexDirection: 'row' }}>
                                <IconButton onClick={handleDelete} size={'small'}>
                                    <DeleteIcon/>
                                </IconButton>&nbsp;&nbsp;
                                <IconButton onClick={handleEdit} size={'small'}>
                                    <EditIcon/>
                                </IconButton>&nbsp;&nbsp;
                                {onClone && <IconButton onClick={handleClone} size={'small'} title="کپی ساختار">
                                    <FileCopyIcon/>
                                </IconButton>}&nbsp;&nbsp;
                                <IconButton onClick={handleAdd} size={'small'}>
                                    <AddCircleOutlineIcon/>
                                </IconButton>
                            </div>
                        )}
                    </div>
                </div>
            }
        >
            {children}
        </StyledTreeItem>
    )
}

export default function CustomizedTreeView({ data, onAdd, onDelete, onEdit, onClone, onClick }) {
    const { classes } = useStyles()
    return (
        <SimpleTreeView
            className={classes.root}
            slots={{
                collapseIcon: MinusSquare,
                expandIcon: PlusSquare,
                endIcon: CloseSquare,
            }}
        >
            {data.map((item) => (
                <ItemByChildren
                    key={item.id}
                    onClick={onClick}
                    onEdit={onEdit}
                    onDelete={onDelete}
                    onClone={onClone}
                    node={item}
                    onAdd={onAdd}
                    name={item.name}
                    itemId={item.id}
                >
                    {item.children && item.children !== undefined ? item.children : null}
                </ItemByChildren>
            ))}
        </SimpleTreeView>
    )
}

const ItemByChildren = ({ name, children, itemId, onAdd, node, onDelete, onEdit, onClone, onClick }) => {
    return (
        <Item
            itemId={itemId}
            label={name}
            node={node}
            onAdd={onAdd}
            onEdit={onEdit}
            onClickNode={e => () => { if (onClick) onClick(e) }}
            onDelete={onDelete}
            onClone={onClone}
        >
            {children === undefined ? null : children && children.length ? children.map(ch => (
                <ItemByChildren
                    key={ch.id}
                    onEdit={onEdit}
                    onClick={onClick}
                    onAdd={onAdd}
                    node={ch}
                    name={ch.name}
                    onDelete={onDelete}
                    onClone={onClone}
                    itemId={ch.id}
                >
                    {ch.children}
                </ItemByChildren>
            )) : null}
        </Item>
    )
}
