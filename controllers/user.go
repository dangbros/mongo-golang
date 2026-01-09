package controllers

import (
	"net/http"

	"gopkg.in/mgo.v2"
)

type UserController struct {
	session *mgo.Session
}

func NewUserController(s *mgo.Session) *UserController {
	return &UserController{s}
}

func (uc UserController) GetUser(w http.ResponseWriter, r *http.Request) {

}

func (uc UserController) CreateUser() {

}

func (uc UserController) DeleteUser() {

}
