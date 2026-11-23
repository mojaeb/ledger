import React from "react"
import { connect } from "react-redux"
import { CallbackComponent } from "redux-oidc"

import userManager from "../utils/userManager"

class CallbackPage extends React.Component {
    constructor(props) {
        super(props)
        this.onSuccess = this.onSuccess.bind(this)
    }
    async onSuccess() {
        try {
            let user = await userManager.getUser()
            if (user && !user.expired) {
                this.props.history.push("/")
            } else {
                this.props.history.push("/login")
            }
        } catch (err) {
            console.error(err)
        }
    }

    render() {
        return (
            <CallbackComponent
                userManager={userManager}
                successCallback={this.onSuccess}
                errorCallback={error => {
                    console.error(error)
                }}
            >
                <div>Redirecting...</div>
            </CallbackComponent>
        )
    }
}

export default CallbackPage
