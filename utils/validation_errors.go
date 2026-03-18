package utils

var ValidationErrors = map[string]string{
	"Name.required":  "الاسم مطلوب",
	"Name.min":       "الاسم يجب أن يحتوي على حرفين على الأقل",
	"Email.required": "البريد الإلكتروني مطلوب",
	"Email.email":    "البريد الإلكتروني غير صالح",
}