package utils

const (
	TxnTypeIncome  = "income"
	TxnTypeExpense = "expense"
)

// TranslateType returns the Vietnamese translation of the database transaction type.
func TranslateType(t string) string {
	if t == TxnTypeIncome {
		return "Thu Nhập"
	} else if t == TxnTypeExpense {
		return "Chi Tiêu"
	}
	return t
}

// TranslateCategory returns the Vietnamese translation of the database category.
func TranslateCategory(category string) string {
	dict := map[string]string{
		"food":          "Ăn uống",
		"transport":     "Di chuyển",
		"housing":       "Nhà ở",
		"entertainment": "Giải trí",
		"income":        "Thu nhập",
		"salary":        "Lương",
		"utilities":     "Tiện ích (Điện, Nước, Mạng)",
		"shopping":      "Mua sắm",
		"health":        "Sức khỏe",
		"education":     "Giáo dục",
		"investment":    "Đầu tư",
		"gifts":         "Quà tặng",
		"other":         "Khác",
	}

	if val, ok := dict[category]; ok {
		return val
	}
	return category
}
