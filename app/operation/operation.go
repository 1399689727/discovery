package operation

type Operation interface {
	Query() error
	Update() error
	UpdateForce() error
	Delete() error
}
