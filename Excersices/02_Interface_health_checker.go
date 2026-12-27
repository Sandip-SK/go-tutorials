package main
import "fmt"

type AWS struct {
    Region string
}

type Kubernetes struct {
    ClusterName string
}

type HealthChecker interface {
	CheckHealth() error
}

func (a AWS) CheckHealth() error {
	fmt.Printf("Checking health of AWS region: %s\n", a.Region)
	return nil
}

func (k Kubernetes) CheckHealth() error {
	fmt.Printf("Checking health of Kubernetes cluster: %s\n", k.ClusterName)
	return nil
}

func RunHealthCheck(h HealthChecker) error {
    return h.CheckHealth()
}

func main() {
	aws := AWS{Region: "us-west-2"}
	k8s := Kubernetes{ClusterName: "my-cluster"}
	
RunHealthCheck(aws)
RunHealthCheck(k8s)
}