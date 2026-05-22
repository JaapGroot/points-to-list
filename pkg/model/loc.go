package model

type Location struct {
	City      string `json:"city"`
	Stnumber  string `json:"stnumber"`
	Staddress string `json:"staddress"`
}

type Loc2 struct {
	Address struct {
		Road        string `json:"road"`
		Town        string `json:"town"`
		Village     string `json"village"`
		HouseNumber string `json:"house_number"`
		City        string `json:"city"`
	} `json:"address"`
}

// https://nominatim.openstreetmap.org/reverse?format=jsonv2&lat=52.782259&lon=4.800226&addressdetails=1
