package main

import (
	laravel "go.laravel.com"
	"negden.website/bootstrap"
)

func main() { laravel.Run(bootstrap.Options()) }
