package main

func main() {
	cvs := NewLogginService(&priceFetcher{})
	server := NewAPIServer(":3000", cvs)
	server.Run()
}
