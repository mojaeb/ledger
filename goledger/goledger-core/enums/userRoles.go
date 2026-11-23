package enums

type userRole struct {
	ADMIN      string
	ACCOUNTANT string
	CASHIER    string
}

func UserRoles() *userRole {
	return &userRole{
		"admin",
		"accountant",
		"cashier",
	}
}
