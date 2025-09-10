package cache

import (
	"registration/models"
	"errors"
)

var cache = make(map[string]struct {
	UserData models.SignUp
	Otp      string
})

func Set(otp string, userData models.SignUp) error {

	_, ok := cache[userData.Gmail]
	if ok {
		return errors.New("gmail is alredy exists")
	}

	cache[userData.Gmail] = struct {
		UserData models.SignUp
		Otp      string
	}{UserData: userData, Otp: otp}

	return nil
}

func Get(gmail, otp string) (models.SignUp, error) {

	data, ok := cache[gmail]
	if !ok {
		return models.SignUp{}, errors.New("gmail is error")
	}
	if data.Otp != otp {
		return models.SignUp{}, errors.New("invalid otp")
	}

	return models.SignUp{
		Username: data.UserData.Username,
		Gmail:    data.UserData.Gmail,
		Password: data.UserData.Password,
	}, nil
}
