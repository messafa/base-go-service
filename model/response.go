package model

type Response struct {
	Status  string      `json:"status"`           // "success" أو "error"
	Message string      `json:"message"`          // رسالة توضيحية
	Count   int         `json:"count,omitempty"`  // عدد العناصر إذا موجود
	Data    interface{} `json:"data,omitempty"`   // البيانات (مصفوفة أو كائن)
}