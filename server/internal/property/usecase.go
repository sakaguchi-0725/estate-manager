package property

type UseCase struct {
	store        Store
	imageBaseURL string
}

func New(s Store, imageBaseURL string) *UseCase {
	return &UseCase{store: s, imageBaseURL: imageBaseURL}
}
