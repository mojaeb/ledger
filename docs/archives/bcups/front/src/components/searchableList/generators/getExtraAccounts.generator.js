function generateExtraAccount() {
    let groups = []
    const datas = [
        { name: "bank", id: 10, code: "212" },
        { name: "person", id: 11, code: "244" },
        { name: "expense", id: 12, code: "215" },
        { name: "other", id: 13, code: "32" },
    ]
    for (let account of datas) {
        let group = { name: "", id: "", code: "", status: false }
        group.children = [account]
        groups.push(group)
    }
    return groups
}

export default generateExtraAccount
