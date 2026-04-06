package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/berrybytes/01cloud-status/pkg/v1/models"

	"github.com/sirupsen/logrus"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/watch"
)

type IEvent interface {
	GetServiceStatus() ([]ServiceStatus, error)
	GetEvents(namespace string)
}

type ServiceStatus struct {
	Name          string
	Type          string
	IsOperational bool
}

func (s Service) GetServiceStatus() ([]ServiceStatus, error) {
	namespace := os.Getenv("NAMESPACE")
	if namespace == "" {
		logrus.Error("namespace is required")
		return nil, errors.New("namespace is required")
	}

	services := strings.Split(os.Getenv("SERVICES"), ",")
	status := make([]ServiceStatus, 0, len(services))

	deployments, err := s.client.AppsV1().Deployments(namespace).List(context.Background(), metav1.ListOptions{})
	if err != nil {
		logrus.Error(err)
		return nil, errors.New("can't get deployments")
	}

	for _, deploy := range deployments.Items {
		if slices.Contains(services, deploy.Name) {
			isOperational := false
			kind := "Warning"
			if deploy.Status.ReadyReplicas == deploy.Status.Replicas {
				isOperational = true
				kind = "Normal"
			} else if deploy.Status.ReadyReplicas == 0 {
				kind = "Critical"
			}
			status = append(status, ServiceStatus{
				Name:          deploy.Name,
				IsOperational: isOperational,
				Type:          kind,
			})
		}
	}

	return status, nil
}

func (s Service) GetEvents(namespace string) {
	for {
		// timeout := int64(60)
		watcher, err := s.client.CoreV1().Events(namespace).Watch(context.Background(), metav1.ListOptions{
			// TimeoutSeconds: &timeout,
		})
		// fmt.Println("________Watcher created________")
		if err != nil {
			log.Fatal(err.Error())
		}

		// Process the events
		ch := watcher.ResultChan()

		s.processEvents(ch)
		// fmt.Println("restarting....")
		time.Sleep(5 * time.Second)
	}
}

var lastTimestamp = time.Time{}

func (s Service) processEvents(ch <-chan watch.Event) {
	for {
		event, ok := <-ch
		if !ok {
			// fmt.Println("____________Channel closed___________")
			lastTimestamp = lastTimestamp.Add(time.Second)
			return
		}
		evt := event.Object.(*v1.Event)
		if evt.CreationTimestamp.Time.After(lastTimestamp) || evt.CreationTimestamp.Time.Equal(lastTimestamp) {

			switch event.Type {
			case watch.Added:
				fmt.Printf("Event added: %s - %s - %s - %s\n", evt.InvolvedObject.Name, evt.Message, evt.CreationTimestamp, evt.Type)
				eventlog := models.EventLogs{
					Name:           evt.InvolvedObject.Name,
					Message:        evt.Message,
					FirstTimestamp: evt.CreationTimestamp.Time,
					Type:           evt.Type,
					Reason:         evt.Reason,
					Count:          int(evt.Count),
				}
				// s.dbsvc.StoreEvent(&eventlog)
				s.preprocessEvent(&eventlog)

			case watch.Modified:
				fmt.Printf("Event modified: %s - %s - %s - %s\n", evt.InvolvedObject.Name, evt.Message, evt.FirstTimestamp, evt.Type)
			case watch.Deleted:
				fmt.Printf("Event deleted: %s - %s - %s - %s\n", evt.InvolvedObject.Name, evt.Message, evt.FirstTimestamp, evt.Type)
			case watch.Error:
				fmt.Printf("Error watching events: %v\n", event.Object)
			}

			lastTimestamp = evt.FirstTimestamp.Time
		}

	}
}

func (s Service) preprocessEvent(log *models.EventLogs) {
	services := strings.Split(os.Getenv("SERVICES"), ",")

	for _, service := range services {
		if strings.HasPrefix(log.Name, service) {
			namespace := os.Getenv("NAMESPACE")
			deployment, err := s.client.AppsV1().Deployments(namespace).Get(context.Background(), service, metav1.GetOptions{})
			if err != nil {
				logrus.Error(err)
				return
			}

			log.ReadyReplicas = int(deployment.Status.ReadyReplicas)
			if log.Reason == "Killing" {
				log.ReadyReplicas = int(deployment.Status.UnavailableReplicas)
			}
			log.Replicas = int(deployment.Status.Replicas)
			log.Name = service
			log.DisplayMsg = fmt.Sprintf("%s %s with %d/%d instances", log.Reason, service, log.ReadyReplicas, log.Replicas)
			_ = s.dbsvc.StoreEvent(log)
			return
		}
	}
}
