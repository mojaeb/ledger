function generateDatas(datas) {
    let groups = []
    for (let account of datas) {
        let index = groups.findIndex(element => {
            return element.id === account.group_id
        })
        let group = account.group
        if (index < 0) {
            group.children = [account]
            group.status = true
            groups.push(account.group)
        } else {
            groups[index].children.push(account)
        }
    }

    return groups
}

export default generateDatas
