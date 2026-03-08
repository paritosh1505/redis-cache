package main

import (
	"fmt"

	"github.com/redis/go-redis/v9"
)

type cache interface {
	Get(key string) (string, error)
	Set(key string, value string) error
}
type Storage struct {
	entry  map[string]string
	cacher cache
}

func NewStorage(c cache) *Storage {
	return &Storage{
		entry: map[string]string{
			"1": "Hi my name is Roy",
			"2": "This is very hot coffee",
			"3": "Lets go to Singapore",
		},
		cacher: c,
	}
}
func (s *Storage) Set(key string, val string) {
	s.entry[key] = val
	fmt.Println("Setting key to internal storage")
}
func (s *Storage) Get(key string) string {
	val, err := s.cacher.Get(key)
	if err == nil {
		fmt.Println("Its cache HIT")
		return val
	}
	fmt.Println("Cache miss now check internal storage")
	valStorage := s.entry[key]
	fmt.Println("setting miss key to redis.....")
	errval := s.cacher.Set(key, valStorage)
	if errval != nil {
		fmt.Println("Error while setting the redis key", errval)
		return ""
	}
	return valStorage
}
func main() {
	Conn := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})
	obj := NewStorage((NewRedisClient(Conn)))
	obj.Get("1")
	obj.Get("3")
	obj.Get("5")

}
