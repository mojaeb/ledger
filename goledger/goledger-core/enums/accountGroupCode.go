package enums

type accountGroupCode struct {
	CURRENT_ASSETS        int // داراییهای جاری
	FIXED_ASSETS          int // دارایی ثابت
	CURRENT_LIABILITIES   int // بدهی های جاری
	LONG_TIME_LIABILITIES int // بدهی های بلند مدت
	EQUITY                int // حقوق صاحبان سهام
	REVENUES              int // درآمد ها
	EXPENSES              int // هزینه ها
	FIXED_PRICE           int // قیمت تمام شده
	DISCIOLINARY_ACCOUNTS int // حسابه های انتظامی
}

func AccountGroupCodes() *accountGroupCode {
	return &accountGroupCode{
		1, 2, 3, 4, 5, 6, 7, 8, 9,
	}
}
