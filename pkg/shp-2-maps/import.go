package shp2maps

import (
	"app/pkg/model"
	"archive/zip"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

// ImportPointsAuto leest .zip (shapefile), .kml of .kmz en geeft altijd *model.Kml terug.
func ImportPointsAuto(path string) (*model.Kml, error) {
	ext := strings.ToLower(filepath.Ext(path))

	switch ext {
	case ".zip":
		baseName, err := DetectShapefileBaseNameInZip(path)
		if err != nil {
			return nil, err
		}
		return ImportPointsFromZippedShapefile(path, baseName)

	case ".kml":
		kml, err := model.ReadFile(path)
		if err != nil {
			return nil, err
		}
		normalizeKmlPoints(kml, strings.TrimSuffix(filepath.Base(path), ext))
		return kml, nil

	case ".kmz":
		kml, err := ImportPointsFromKMZ(path)
		if err != nil {
			return nil, err
		}
		normalizeKmlPoints(kml, strings.TrimSuffix(filepath.Base(path), ext))
		return kml, nil

	default:
		return nil, fmt.Errorf("unsupported input extension %q (expected .zip, .kml or .kmz)", ext)
	}
}

func ImportPointsFromKMZ(kmzPath string) (*model.Kml, error) {
	zr, err := zip.OpenReader(kmzPath)
	if err != nil {
		return nil, err
	}
	defer zr.Close()

	// Pak de eerste .kml die je vindt (meestal doc.kml)
	for _, f := range zr.File {
		if strings.HasSuffix(strings.ToLower(f.Name), ".kml") {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()

			kml, err := model.Decode(rc)
			if err != nil {
				return nil, err
			}
			return kml, nil
		}
	}

	return nil, fmt.Errorf("no .kml found inside %s", kmzPath)
}

// normalizeKmlPoints zorgt dat je downstream code altijd consistente coordinates krijgt: "lon,lat,0".
func normalizeKmlPoints(kml *model.Kml, fallbackName string) {
	if kml == nil {
		return
	}

	if kml.Xmlns == "" {
		kml.Xmlns = "http://www.opengis.net/kml/2.2"
	}

	if kml.Document.Name == "" {
		kml.Document.Name = fallbackName
	}

	for i := range kml.Document.Placemark {
		if kml.Document.Placemark[i].Point == nil {
			continue
		}

		c := strings.TrimSpace(kml.Document.Placemark[i].Point.Coordinates)
		if c == "" {
			continue
		}

		// Sommige KML's hebben whitespace/newlines; en soms ontbreekt altitude.
		coordinateParts := strings.Fields(c)
		if len(coordinateParts) == 0 {
			continue
		}

		parts := strings.Split(coordinateParts[0], ",")
		if len(parts) < 2 {
			continue
		}

		lon := strings.TrimSpace(parts[0])
		lat := strings.TrimSpace(parts[1])

		if _, err1 := strconv.ParseFloat(lon, 64); err1 == nil {
			if _, err2 := strconv.ParseFloat(lat, 64); err2 == nil {
				kml.Document.Placemark[i].Point.Coordinates = lon + "," + lat + ",0"
			}
		}
	}
}
