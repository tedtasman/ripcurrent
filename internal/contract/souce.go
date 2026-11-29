package contract

type Source interface {
	Read() ([]byte, error)
}
