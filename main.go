package main

import "abshar-test/router"

func main() {
	
	r := router.SetupRouter()
	r.Run(":8080")
}