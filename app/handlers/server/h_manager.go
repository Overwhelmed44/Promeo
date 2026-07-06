package server

type HandlerManager struct {
	apiSecretKey string
}

func NewHandlerManager(apiSecretKey string) *HandlerManager {
	return &HandlerManager{
		apiSecretKey: apiSecretKey,
	}
}
