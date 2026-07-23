package main

import (
	kmlhelper "app/pkg/kml-helper"
	"app/pkg/model"
	shp2maps "app/pkg/shp-2-maps"
	"log"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

func main() {
	const (
		outputBase = "output"
		maxPerFile = 2000
		colour     = kmlhelper.Red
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
	inputXLSX, err := kmlhelper.FindSingleFileByExt(".", ".xlsx", map[string]bool{
		"output.xlsx": true, // exclude only this one
	})
	if err != nil {
		log.Fatal(err)
	}

	// baseName, err := shp2maps.DetectShapefileBaseNameInZip(zipPath)
	// if err != nil {
	// 	log.Fatal(err)
	// }

	f, err := excelize.OpenFile(inputXLSX)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			log.Println("close spreadsheet:", err)
		}
	}()

	rowMap, err := buildExcelLookup(f)
	if err != nil {
		log.Fatal(err)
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

	total := float64(len(kml.Document.Placemark))

	styleID, err := kmlhelper.EnsureIconStyle(kml, colour)
	if err != nil {
		log.Fatal(err)
	}

	for i := range kml.Document.Placemark {
		pm := &kml.Document.Placemark[i]

		num, woonplaats, straat, sortim := placemarkFields(pm)
		key := num + woonplaats + straat
		namePrefix := rowMap[key]
		displayName := strings.Join([]string{namePrefix, woonplaats, sortim}, " - ")

		pm.StyleUrl = "#" + styleID
		pm.Name = displayName
		pm.ExtendedData.Data = append(pm.ExtendedData.Data, model.SimpleData{Name: "naam", Value: displayName})

		if total > 0 {
			log.Printf("%d%%", int(math.Round(float64(i)/total*100)))
		}
	}

	sort.SliceStable(kml.Document.Placemark, func(i, j int) bool {
		splitI := strings.Split(kml.Document.Placemark[i].Name, " - ")
		splitJ := strings.Split(kml.Document.Placemark[j].Name, " - ")

		numberI, _ := strconv.Atoi(splitI[0])
		numberJ, _ := strconv.Atoi(splitJ[0])

		return numberI < numberJ
	})

	if err := kmlhelper.WriteKMLSplit(*kml, outputBase, maxPerFile); err != nil {
		log.Fatal(err)
	}
}

func buildExcelLookup(f *excelize.File) (map[string]string, error) {
	sheet := f.GetSheetName(0)
	rows, err := f.GetRows(sheet)
	if err != nil {
		return nil, err
	}

	lookup := make(map[string]string, len(rows))
	for _, row := range rows {
		// Expected columns used below: [1] (name), [2] (woonplaats), [3] (straat), [4] (elementnum)
		if len(row) <= 4 || row[4] == "" {
			continue
		}

		num := strings.TrimLeft(row[4], "0")
		key := num + row[2] + row[3]
		lookup[key] = row[1]
	}

	return lookup, nil
}

func placemarkFields(pm *model.Placemark) (num, woonplaats, straat, sortim string) {
	for _, d := range pm.ExtendedData.Data {
		switch d.Name {
		case "ELEMENTNUM":
			num = strings.TrimLeft(d.Value, "0")
		case "WOONPLAATS":
			woonplaats = d.Value
		case "STRAAT":
			straat = d.Value
		case "BOOMSORTIM":
			sortim = d.Value
		}
	}

	return num, woonplaats, straat, sortim
}
