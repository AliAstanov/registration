package handlers

import (
	"registration/config"
	"registration/storage"
)

type handler struct {
	storage storage.StorageI
	cfg config.Config
}

func NewHandler(storage storage.StorageI,cfg config.Config) handler {
	return handler{
		storage: storage,
		cfg: cfg,
	}
}
