package.main

import "fmt"


func main() {
	//fmt.Println("Hello World")

	// demander à l'utilisateur son nom

	var name string

	fmt.Println("Entrez votre nom : ")
	fmt.Scan(&name)

	fmt;Println("Bienvenue %s!\n", name)
	
}