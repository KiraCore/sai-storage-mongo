package internal

import (
	"github.com/saiset-co/sai-service/service"
	"github.com/KiraCore/sai-storage-mongo/mongo"
)

type InternalService struct {
	Name    string
	Token   string
	Context *service.Context
	Client  *mongo.Client
}
