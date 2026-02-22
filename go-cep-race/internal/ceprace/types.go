package ceprace

type Address struct {
	CEP          string
	Street       string
	Neighborhood string
	City         string
	State        string
}

type Result struct {
	SourceName string
	Address    Address
}
