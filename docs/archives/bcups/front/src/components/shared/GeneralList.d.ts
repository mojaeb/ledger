interface deleteOperatorProps {
    onDeleteUrl?: (selectedItem) => string,
    onMessage: (selectedItem: object) => string,
    onTitle: (row) => string,
}

interface editOperatorProps {
    onRedirectUrl: (selectedItem) => string,
    onClick: (selectedItem) => string
}

interface pdfOperatorProps {
    onUrl: (row) => string,
}

interface detailOperatorsProps {
    onRedirect: (row: object) => string
}

type methods = 'get' | 'post'

/**
 * operators get delete and edit and your custom actions in the list
 * the position is left side and open it in the menu
 *
 */
interface operatorProps {
    delete?: deleteOperatorProps,
    edit?: editOperatorProps,
    pdf?: pdfOperatorProps,
    detail?: detailOperatorsProps,
}

interface columnFilterProps {
    icon: React.ReactNode,
    responseMapper: string,
    getUrl: string,
    method: {
        group: () => string,
        groupName: () => string,
        groupKey: () => string,
    }
}

type OPERATOR = 'eq' | 'cn' | 'bt' | 'gt' | 'lt'


interface filterProps {
    fieldName: string,
    value: string,
    operator: OPERATOR

}

interface columnProps {
    key: string,
    label: string,
    i18nLabel: string,
    filterable: boolean,
    type: object,
    filterOperator: OPERATOR,
    labelType?: 'text' |
        'number' |
        'link' |
        'price' |
        'datetime',
    width: string,
    additionalComponent: React.ReactNode,
    withStyles: (row, theme) => object,
    link: () => string,
    filterProps: columnFilterProps,
    sortable: boolean,
    formatFilter: (item) => any,
    onFormatLabel: (item) => any,
    format: (row: object, key: number) => any
}

interface footerItemProps {
    key: string,
    value: string,
}

interface tabProps {
    name: string,
    key: string,
}

type tabKey = string;

interface rowObject {
    id?: any,
}

interface refProps {
    onReload: () => void
}

type translation = string

export interface GeneralListProps {
    hasPagination?: boolean,
    operators?: operatorProps,
    columns: Array<columnProps>,
    url: string,
    initialDataState?: any,
    rowsMapper?: () => [],
    tabs?: Array<tabProps>,
    onChangeTab?: () => void,
    selectedTab?: tabKey,
    responseMapper?: () => any,
    optionalFilters?: Array<filterProps>,
    additionalTableComponent?: React.ReactNode,
    enabledRequest?: boolean,
    loading?: boolean,
    onGetSuccess?: () => void,
    onClickRow?: (row: rowObject) => void,
    onAdd?: () => void,
    ref?: React.Ref<refProps>
    label: translation,
    hasPdf?: boolean,
    isFilterBody?: boolean,
    ignoreBookId?: boolean,
    method?: methods,
    onDeleteSucceed?: () => {},
    headerStartAdornment?: JSX.Element,
    onShowList?: (filters) => boolean,
    optionalQueryParams?: string,
    onOpenMenu?: (row, e) => void,
    onFormatFooterItems?: (state) => Array<footerItemProps>,
}


export default function GeneralList(props: GeneralListProps): JSX.Element