package models

type Book struct {
	ISBN string `json:"isbn"`
	Title string `json:"title"`
	Price float64 `json:"price"`
	Publisher string `json:"Publisher"`
}