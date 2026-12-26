package main
import "fmt"
import "errors"

type Service struct {
	Name  string
	Host  string
	Port  int
	Status bool
}
func CheckPort(s Service) error {
	if s.Port > 0 && s.Port < 65536 {
		return nil
	}
	return errors.New("Invalid Port")
}

func (s Service) GetAddress() (string, error) {
	result := CheckPort(s)
	if result == nil{
		return s.Host + ":" + fmt.Sprintf("%d", s.Port), nil
	} else {
		return "", result
	}
}

func printService(s Service) {
	fmt.Println("Service Name: ", s.Name)
	fmt.Println("Service Host: ", s.Host)
	fmt.Println("Service Port: ", s.Port)
	address, err := s.GetAddress()
	if err == nil {
		fmt.Println("Service Address: ", address)
	} else {
		fmt.Println("Error getting service address: ", err)
	}
	if s.Status {
		fmt.Println("Service Status: Active")
	}
}

func main(){
	var API Service
	API.Name = "API"
	API.Host = "192.128.27.89"
	API.Port = 5000
	API.Status = true

	var PostgresSQL Service
	PostgresSQL.Name = "PostgresSQL"
	PostgresSQL.Host = "postgre.abdcd.host"
	PostgresSQL.Port = 13000
	PostgresSQL.Status = true

	var Redis Service
	Redis.Name = "Redis"
	Redis.Host = "redis.cache.something"
	Redis.Port = 8000
	Redis.Status = true

	printService(API)
	printService(PostgresSQL)
	printService(Redis)
}