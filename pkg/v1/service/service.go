package service

import (
	"os"

	"github.com/berrybytes/01cloud-status/pkg/v1/repository"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

type IService interface {
	IEvent
}
type Service struct {
	client *kubernetes.Clientset
	dbsvc  repository.IRepository
}

func NewService(client *kubernetes.Clientset, dbsvc repository.IRepository) IService {
	return Service{
		client: client,
		dbsvc:  dbsvc,
	}
}

func CreateClient() (*kubernetes.Clientset, error) {
	kubeconfig := os.Getenv("KUBECONFIG")
	var config *rest.Config
	var err error

	// use the current context in kubeconfig
	config, err = clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		panic(err.Error())
	}

	// create the clientset
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		panic(err.Error())
	}

	return clientset, nil
}
