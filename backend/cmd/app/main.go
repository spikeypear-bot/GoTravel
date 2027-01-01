package app

import (
	"fmt"
	"net/http"
)

func main(){
	http.HandleFunc("/",helloHandler)
	fmt.Println("Server listening on http://localhost:8080")
	http.ListenAndServe(":8080", nil)

} 

func helloHandler(w http.ResponseWriter,r *http.Request){ 
	fmt.Fprintln(w,"Checklist for Chezanne Pham and Teoh Hao Ming")
}

func addToListHandler(w http.ResponseWriter,r *http.Request){
	
}

func removeFromListHandler(w http.ResponseWriter,r *http.Request){


}


