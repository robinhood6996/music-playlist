package routers

import (
	"github.com/gorilla/mux"
	musicController "main.go/controllers"
)

func Router() *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/musics", musicController.GetMusicList).Methods("GET")
	r.HandleFunc("/musics", musicController.CreateMusic).Methods("POST")
	r.HandleFunc("/musics/{id}", musicController.MarkMusicAsPlayed).Methods("PUT")
	r.HandleFunc("/musics/{id}", musicController.DeleteMusic).Methods("DELETE")
	return r
}
