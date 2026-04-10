package main

// File này chỉ để đảm bảo tất cả các file .go được biên dịch khi chạy main.go
// Không cần thực hiện bất kỳ thao tác nào trong file này

// _ là "blank identifier", được sử dụng để đảm bảo compiler không bỏ qua các import
var _ = imageGenerator

// Các biến giả để liên kết tới các file khác
var (
	imageGenerator int
)

func init() {
	// Đặt giá trị 0 cho các biến giả này để chúng không ảnh hưởng tới bộ nhớ
	imageGenerator = 0
}
