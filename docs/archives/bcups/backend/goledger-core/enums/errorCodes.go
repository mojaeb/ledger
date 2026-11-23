package enums

type errorCode struct {
	UNKNOWN_ERROR              int
	NOT_FOUND                  int
	INVALID_JOURNAL            int
	JOURNAL_SAVE_ERROR         int
	ACCOUNT_HAS_CHILDREN_ERROR int
	MONGO_START_SESSION_ERROR  int
	ACCOUNT_GROUP_IS_Null      int
	JWT_ERROR                  int
	INVALID_PASSWORD           int
	USER_NOT_FOUND             int
	INVALID_USER_STATUS        int
	UNAUTHORIZED               int
	INVALID_JWT                int
	NO_PERMISSION              int
	INVALID_TEMPLATE           int
	ZERO_AMOUNT                int
	ACCOUNT_HAS_TRANSACTION    int
	ACCOUNT_NOT_FOUND          int
	ALREADY_PAIED              int
}

func ErrorCodes() *errorCode {
	return &errorCode{
		100,
		101,
		102,
		103,
		104,
		105,
		106,
		107,
		108,
		109,
		110,
		111,
		112,
		113,
		114,
		115,
		116,
		117,
		118,
	}
}
