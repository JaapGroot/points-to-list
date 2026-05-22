package model

import (
	"bytes"
	"encoding/xml"
	"io"
	"os"
)

type Kml struct {
	XMLName  xml.Name `xml:"kml"`
	Text     string   `xml:",chardata"`
	Xmlns    string   `xml:"xmlns,attr"`
	Document struct {
		Text     string  `xml:",chardata"`
		Name     string  `xml:"name"`
		Style    []Style `xml:"Style"`
		StyleMap struct {
			Text string `xml:",chardata"`
			ID   string `xml:"id,attr"`
			Pair []struct {
				Text     string `xml:",chardata"`
				Key      string `xml:"key"`
				StyleUrl string `xml:"styleUrl"`
			} `xml:"Pair"`
		} `xml:"StyleMap"`
		Placemark []Placemark `xml:"Placemark"`
	} `xml:"Document"`
}

type Placemark struct {
	Text         string `xml:",chardata"`
	Name         string `xml:"name"`
	Description  string `xml:"description"`
	StyleUrl     string `xml:"styleUrl"`
	ExtendedData struct {
		Text string       `xml:",chardata"`
		Data []SimpleData `xml:"Data"`
	} `xml:"ExtendedData"`
	Point struct {
		Text        string `xml:",chardata"`
		Coordinates string `xml:"coordinates"`
	} `xml:"Point"`
}

type Style struct {
	Text       string    `xml:",chardata"`
	ID         string    `xml:"id,attr"`
	IconStyle  IconStyle `xml:"IconStyle"`
	LabelStyle struct {
		Text  string `xml:",chardata"`
		Scale string `xml:"scale"`
	} `xml:"LabelStyle"`
}

type IconStyle struct {
	Text    string  `xml:",chardata"`
	Color   string  `xml:"color"`
	Scale   string  `xml:"scale"`
	Icon    Icon    `xml:"Icon"`
	HotSpot HotSpot `xml:"hotSpot"`
}

type Icon struct {
	Text string `xml:",chardata"`
	Href string `xml:"href"`
}

type HotSpot struct {
	Text   string `xml:",chardata"`
	X      string `xml:"x,attr"`
	Xunits string `xml:"xunits,attr"`
	Y      string `xml:"y,attr"`
	Yunits string `xml:"yunits,attr"`
}

type SimpleData struct {
	Text  string `xml:",chardata"`
	Name  string `xml:"name,attr"`
	Value string `xml:"value"`
}

type Trimmer struct {
	dec *xml.Decoder
}

func (tr Trimmer) Token() (xml.Token, error) {
	t, err := tr.dec.Token()
	if cd, ok := t.(xml.CharData); ok {
		t = xml.CharData(bytes.TrimSpace(cd))
	}
	return t, err
}

// Decode reads a KML document from r.
func Decode(r io.Reader) (*Kml, error) {
	raw := xml.NewDecoder(r)
	dec := xml.NewTokenDecoder(Trimmer{raw})

	var kml Kml
	if err := dec.Decode(&kml); err != nil {
		return nil, err
	}

	return &kml, nil
}

// ReadFile reads and decodes a KML document from disk.
func ReadFile(path string) (*Kml, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	return Decode(f)
}
