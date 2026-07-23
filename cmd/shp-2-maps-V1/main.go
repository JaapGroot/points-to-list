package main

import (
	kmlhelper "app/pkg/kml-helper"
	shp2maps "app/pkg/shp-2-maps"
	"bytes"
	"encoding/xml"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/xuri/excelize/v2"
)

func main() {
	const (
		outputBase  = "output"
		maxPerFile  = 2000
		colour      = kmlhelper.Purple
		startNumber = 140
		sorting     = true
		prefix      = ""
	)

	inputPath, err := kmlhelper.FindSingleFileByExt(".", ".zip", nil)
	if err != nil {
		// geen zip? probeer kml
		inputPath, err = kmlhelper.FindSingleFileByExt(".", ".kml", nil)
		if err != nil {
			// geen kml? probeer kmz
			inputPath, err = kmlhelper.FindSingleFileByExt(".", ".kmz", nil)
			if err != nil {
				log.Fatal("no .zip (shapefile), .kml or .kmz found")
			}
		}
	}

	kml, err := shp2maps.ImportPointsAuto(inputPath)
	if err != nil {
		log.Fatal(err)
	}

	pointCount := 0
	polygonCount := 0

	for _, placemark := range kml.Document.Placemark {
		if placemark.Point != nil {
			pointCount++
		}

		if placemark.Polygon != nil {
			polygonCount++
		}
	}

	log.Printf("Loaded %d points and %d polygons", pointCount, polygonCount)

	styleID, err := kmlhelper.EnsureIconStyle(kml, colour)
	if err != nil {
		log.Fatal(err)
	}

	md := kmlhelper.RetrieveAddressInformation(kml, styleID, startNumber-1, sorting, prefix)

	row := 0

	f := excelize.NewFile()
	f.SetActiveSheet(0)
	for i := range md {
		row++

		fields := []string{
			"ID",
			"STAMDIAMET",
			"SOORTNAAM",
			"BOOMHOOGTE",
		}

		if md[i].Town == "" {
			md[i].Town = "Schiphol-Rijk"
		}

		fieldsArray := []string{
			strconv.Itoa(row + startNumber - 1),
			md[i].Town,
			md[i].Road,
			md[i].HouseNumber,
			//kml.Document.Placemark[i].Description,
		}

		fieldsArray = append(fieldsArray, kmlhelper.GetFieldDataFromKML(md[i].MapsData.ExtendedData.Data, fields)...)

		if err := kmlhelper.InsertExcelValues(f, row, "Sheet1", fieldsArray...); err != nil {
			log.Fatalf("failed to insert values in excel: %v", err)
		}
	}

	file, _ := xml.MarshalIndent(kml, "", " ")

	file = bytes.Replace(file, []byte("&#xA;"), []byte(""), -1)

	log.Println("write to xlsx and kml file")

	_ = os.WriteFile("output.kml", file, 0644)
	if err := f.SaveAs("output.xlsx"); err != nil {
		fmt.Println(err)
	}
}
