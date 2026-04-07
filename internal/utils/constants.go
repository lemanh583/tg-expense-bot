package utils

import "time"

const (
	TxnTypeIncome  = "income"
	TxnTypeExpense = "expense"
)

var Location *time.Location

func init() {
	loc, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	if err != nil {
		loc = time.FixedZone("Asia/Ho_Chi_Minh", 7*3600)
	}
	Location = loc
}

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
