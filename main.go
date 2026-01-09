package main

import (
	"net/http"

	"github.com/dangbros/mongo-golang/controllers"
	"github.com/julienschmidt/httprouter"
	"gopkg.in/mgo.v2"
)

func main() {
	router := httprouter.New()
	uc := controllers.NewUserController(getSession())
	router.GET("/user/:id", uc.GetUser())
	router.POST("/user", uc.CreateUser())
	router.DELETE("/user/delete", uc.DeleteUser())
	err := http.ListenAndServe("localhost:9000", router)
	if err != nil {
		panic(err)
	}
}

func getSession() *mgo.Session {
	session, err := mgo.Dial("mongodb://localhost:27107")
	if err != nil {
		panic(err)
	}
	return session
}
