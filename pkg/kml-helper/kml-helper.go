package kmlhelper

import (
	"app/pkg/geometry"
	"app/pkg/model"
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

const (
	Yellow      = "YELLOW"
	Orange      = "ORANGE"
	Purple      = "PURPLE"
	DarkBlue    = "DARKBLUE"
	Red         = "RED"
	Green       = "GREEN"
	Blue        = "BLUE"
	BurgundyRed = "BURGUNDYRED"
	Turquoise   = "TURQUOISE"
)

type ModelData struct {
	MapsData    model.Placemark
	Road        string
	Town        string
	HouseNumber string
}

func GetFieldDataFromKML(input []model.SimpleData, fields []string) []string {
	// Preserve the order of `fields` in the output.
	fieldData := make([]string, 0, len(fields))
	for _, f := range fields {
		for _, d := range input {
			if d.Name == f {
				fieldData = append(fieldData, d.Value)
				break
			}
		}
	}

	return fieldData
}

func InsertExcelValues(file *excelize.File, row int, sheetName string, values ...string) error {
	for i, v := range values {
		col, err := excelize.ColumnNumberToName(i + 1)
		if err != nil {
			return err
		}
		cell := fmt.Sprintf("%s%d", col, row)
		if err := file.SetCellValue(sheetName, cell, v); err != nil {
			return err
		}
	}

	return nil
}

func EnsureIconStyle(kml *model.Kml, colour string) (string, error) {
	type colourType struct {
		id        string
		colourHex string
	}

	colourMap := map[string]colourType{
		Yellow:      {colourHex: "ff007cf5", id: "icon-1899-FFD600-normal"},
		Orange:      {colourHex: "ff0051e6", id: "icon-1899-E65100-normal"},
		Purple:      {colourHex: "ffb0279c", id: "icon-1899-9C27B0-normal"},
		DarkBlue:    {colourHex: "ffab4939", id: "icon-1899-3949AB-normal"},
		Red:         {colourHex: "ff5252ff", id: "icon-1899-FF5252-normal"},
		Green:       {colourHex: "ff2f8b55", id: "icon-1899-558B2F-normal"},
		Blue:        {colourHex: "ffd18802", id: "icon-1899-0288D1-normal"},
		BurgundyRed: {colourHex: "ff5b18c2", id: "icon-1899-C2185B-normal"},
		Turquoise:   {colourHex: "ffa79700", id: "icon-1899-0097A7-normal"},
	}

	c, ok := colourMap[colour]
	if !ok {
		return "", fmt.Errorf("unknown colour: %s", colour)
	}

	// Add once, reuse everywhere
	for _, s := range kml.Document.Style {
		if s.ID == c.id {
			return c.id, nil
		}
	}

	kml.Document.Style = append(kml.Document.Style, model.Style{
		ID: c.id,
		IconStyle: &model.IconStyle{
			Color: c.colourHex,
			Scale: "1",
			Icon: model.Icon{
				Href: "https://www.gstatic.com/mapspro/images/stock/503-wht-blank_maps.png",
			},
			HotSpot: model.HotSpot{
				X:      "32",
				Xunits: "pixels",
				Y:      "64",
				Yunits: "insetPixels",
			},
		},
	})

	return c.id, nil
}

func EnsurePolygonStyle(kml *model.Kml) string {
	const styleID = "polygon-green"

	for _, s := range kml.Document.Style {
		if s.ID == styleID {
			return styleID
		}
	}

	kml.Document.Style = append(kml.Document.Style, model.Style{
		ID: styleID,
		LineStyle: &model.LineStyle{
			Color: "ff00ff00",
			Width: "2",
		},
		PolyStyle: &model.PolyStyle{
			Color:   "7d00ff00",
			Fill:    "1",
			Outline: "1",
		},
	})

	return styleID
}

func FindKey(list map[string]string, value string) {
	for k, v := range list {
		if value == v {
			fmt.Println(k, ":", v)
		}
	}
}

func WriteKMLSplit(kml model.Kml, baseName string, maxPerFile int) error {
	all := kml.Document.Placemark

	n := len(all)
	if n == 0 {
		// still write a single empty file if you want
		return printToKML(kml, fmt.Sprintf("%s-1.kml", baseName))
	}

	part := 1
	for start := 0; start < n; start += maxPerFile {
		end := start + maxPerFile
		if end > n {
			end = n
		}

		kmlPart := kml

		// Deep copy styles so each file gets its own independent Style objects.
		kmlPart.Document.Style = append([]model.Style(nil), kml.Document.Style...)

		// Deep copy the placemark segment too so rewriting StyleUrl can't affect the original.
		segment := append([]model.Placemark(nil), all[start:end]...)

		kmlPart.Document.Placemark = segment

		filename := fmt.Sprintf("%s-%d.kml", baseName, part)
		if err := printToKML(kmlPart, filename); err != nil {
			return err
		}

		part++
	}

	return nil
}

func printToKML(kml model.Kml, filename string) error {
	out, err := xml.MarshalIndent(kml, "", " ")
	if err != nil {
		return err
	}

	out = bytes.ReplaceAll(out, []byte("&#xA;"), []byte(""))
	log.Println("write kml file:", filename)

	return os.WriteFile(filename, out, 0o644)
}

func FindSingleFileByExt(dir, ext string, exclude map[string]bool) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}

	var matches []string
	ext = strings.ToLower(ext)

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if exclude != nil && exclude[name] {
			continue
		}
		if strings.ToLower(filepath.Ext(name)) == ext {
			matches = append(matches, filepath.Join(dir, name))
		}
	}

	if len(matches) == 0 {
		return "", fmt.Errorf("no %s file found in %s", ext, dir)
	}
	if len(matches) > 1 {
		return "", fmt.Errorf("expected exactly 1 %s file in %s, found %d: %v", ext, dir, len(matches), matches)
	}
	return matches[0], nil
}

func RetrieveAddressInformation(kml *model.Kml, styleURL string, startRow int, sorting bool, prefix string) []ModelData {
	mdSlice := []ModelData{}

	total := float64(len(kml.Document.Placemark))

	startTime := time.Now()
	//lastTime := time.Now()

	for i, k := range kml.Document.Placemark {

		md := ModelData{
			MapsData: k,
		}

		if md.MapsData.ExtendedData == nil {
			md.MapsData.ExtendedData = &model.ExtendedData{}
		}

		if k.ExtendedData != nil {
			for _, f := range k.ExtendedData.Data {
				if f.Name == "locatie" {
					md.Road = f.Value
					break
				}
			}
		}

		md.Town = ""

		log.Printf("Processing row: %d/%d", i+1, int(total))
		coordinate, ok := geometry.CoordinateFromPlacemark(k)
		if !ok {
			log.Printf("Skipping row %d: no usable geometry", i+1)
			continue
		}

		loc := retrieveGEOData(
			strconv.FormatFloat(coordinate.Lat, 'f', -1, 64),
			strconv.FormatFloat(coordinate.Lon, 'f', -1, 64),
		)

		// tijdelijk alleen loggen, nog niet checken op Results
		log.Printf("Geo result row %d: %+v", i+1, loc)

		md.Town = loc.Address.Town
		if md.Town == "" {
			md.Town = loc.Address.Village
		}

		if md.Town == "" {
			md.Town = loc.Address.City
		}

		if md.Town == "" {
			md.Town = "Schiphol-Rijk"
		}

		md.Road = loc.Address.Road
		md.HouseNumber = loc.Address.HouseNumber

		polygonStyleURL := styleURL
		if md.MapsData.Polygon != nil {
			polygonStyleURL = EnsurePolygonStyle(kml)
		}

		md.MapsData.StyleUrl = "#" + polygonStyleURL

		md.MapsData.ExtendedData.Data = append(md.MapsData.ExtendedData.Data,
			model.SimpleData{Name: "plaats", Value: md.Town},
			model.SimpleData{Name: "straat", Value: md.Road},
			model.SimpleData{Name: "sortiment", Value: k.Name},
		)

		runTime := time.Since(startTime)
		avg := runTime.Seconds() / float64((i + 1))
		remaining := avg * (total - float64(i+1))
		expectedEndTime := time.Now().Add(time.Duration(remaining) * time.Second)

		log.Printf("%d%% complete | Row %d: %s %s", int(math.Round(float64(i+1)/total*100)), i, md.Town, md.Road)
		log.Printf("Elapsed: %s | Avg: %.2fs | ETA: %.2fs | Ends at: %s", runTime, avg, avg*(total-float64(i+1)), expectedEndTime.Format("15:04:05"))

		mdSlice = append(mdSlice, md)
		time.Sleep(1 * time.Second)
		ClearScreen()
	}

	if sorting {
		sort.Slice(mdSlice, func(i, j int) bool {
			if mdSlice[i].Town != mdSlice[j].Town {
				return mdSlice[i].Town < mdSlice[j].Town
			}
			return mdSlice[i].Road < mdSlice[j].Road
		})
	}

	kml.Document.Placemark = kml.Document.Placemark[:]

	for i, mD := range mdSlice {
		mD.MapsData.Name = strings.Join([]string{prefix + strconv.Itoa(startRow+i+1), mD.Town, mD.Road}, " - ")
		kml.Document.Placemark[i] = mD.MapsData
	}

	return mdSlice
}

func retrieveGEOData(lat, lon string) model.Loc2 {
	url := "https://geocode.maps.co/reverse?lat=" + lat + "&lon=" + lon + "&api_key=676150135e7a4369116922kzn9fdd34"
	resp, err := http.Get(url)
	if err != nil {
		panic(err)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}
	resp.Body.Close()
	var loc model.Loc2

	json.Unmarshal(body, &loc)

	return loc
}

// This function clears the terminal screen.
func ClearScreen() {
	if runtime.GOOS == "windows" {
		cmd := exec.Command("cmd", "/c", "cls")
		cmd.Stdout = os.Stdout
		cmd.Run()
	} else {
		cmd := exec.Command("clear")
		cmd.Stdout = os.Stdout
		cmd.Run()
	}
}
