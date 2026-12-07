package usecase

import (
	"db/dao"
	"math/rand"
	"time"

	"github.com/oklog/ulid"
)

func RegisterUser(name string, age int) (string, error) {
	t := time.Now()
	entropy := ulid.Monotonic(rand.New(rand.NewSource(t.UnixNano())), 0)
	id := ulid.MustNew(ulid.Timestamp(t), entropy).String()

	if err := dao.InsertUser(id, name, age); err != nil {
		return "", err
	}
	return id, nil
}
