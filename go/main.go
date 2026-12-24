package main

import (
    "fmt"
    _ "image/jpeg"

    pigo "github.com/esimov/pigo/core"
)

func main() {

    img, err := pigo.GetImage("image/test.jpg")

    if err != nil {
        fmt.Println("Erreur :", err)
        return
    }

    fmt.Println("Image chargée !")
    fmt.Println("Largeur :", img.Bounds().Dx())
    fmt.Println("Hauteur :", img.Bounds().Dy())

}