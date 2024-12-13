package usecase

type Provider interface {
	CheckLoginExit(string) (bool, error)
	InsertUserData(string, string) error
	CheckUserData(string, string) (bool, error)
}
