import Axios from 'axios';


const getAllAccountsGenerator = (token, url, tenant, linkParams) => {
    return new Promise((resolve, reject) => {
        if (url === null || url === undefined) {
            resolve([]);
        } else {
            Axios.get(url(linkParams), {
                headers: {
                    Authorization: `Bearer ${token}`,
                    'Content-Type': 'application/json',
                    'X-TenantID': tenant,

                },
            })
                .then(async res => {
                    resolve(res.data.data);
                })
                .catch(err => {
                    reject(err)
                });
        }
    });
};

export default getAllAccountsGenerator;
