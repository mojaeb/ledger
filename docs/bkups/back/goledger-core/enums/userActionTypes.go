package enums

type userActionType struct {
	CREATE string
	UPDATE string
	DELETE string
	READ   string
}

func UserActionTypes() *userActionType {
	return &userActionType{
		CREATE: "create",
		UPDATE: "update",
		DELETE: "delete",
		READ:   "read",
	}
}
