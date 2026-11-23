import { useHistory } from 'react-router-dom'


export default function useRedirect() {
    const history = useHistory();
    return address => {
        history.push(address)
    }
}