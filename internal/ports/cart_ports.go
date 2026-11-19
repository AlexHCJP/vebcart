package ports

type CartRepository interface {
	Create(userId int) error
}
