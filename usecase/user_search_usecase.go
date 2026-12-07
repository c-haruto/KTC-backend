package usecase

import (
	"db/dao"
	"db/model"
)

func SearchUser(name string) ([]model.User, error) {
	return dao.FindUsersByName(name)
}
