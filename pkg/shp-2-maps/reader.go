package shp2maps

import (
	"app/pkg/model"
	"archive/zip"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/jonas-p/go-shp"
)

// ImportPointsFromZippedShapefile reads a zipped shapefile (baseName.* inside),
// converts RD->WGS84, and returns a KML with Point placemarks.
func ImportPointsFromZippedShapefile(zipPath, baseName string) (*model.Kml, error) {
	tmpDir, err := os.MkdirTemp("", "shp-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	if err := unzipNeeded(zipPath, tmpDir, baseName); err != nil {
		return nil, err
	}

	shpPath := filepath.Join(tmpDir, baseName+".shp")
	r, err := shp.Open(shpPath)
	if err != nil {
		return nil, err
	}
	defer r.Close()

	fields := r.Fields()

	kml := &model.Kml{
		Xmlns: "http://www.opengis.net/kml/2.2",
	}
	kml.Document.Name = baseName

	for r.Next() {
		recNo, geom := r.Shape()

		pt, ok := geom.(*shp.Point)
		if !ok {
			// If the SHP contains only points, this won't happen, but keep it safe.
			continue
		}

		// RD (EPSG:28992) -> WGS84
		lon, lat := RDToWGS84(pt.X, pt.Y)

		// Build ExtendedData from DBF fields
		data := make([]model.SimpleData, 0, len(fields)+2)
		for i, f := range fields {
			// f.String() often includes formatting; you might prefer f.Name field,
			// but go-shp exposes name via String(). We'll normalize it a bit.
			name := normalizeDBFFieldName(f.String())
			val := r.ReadAttribute(recNo, i)
			data = append(data, model.SimpleData{Name: name, Value: val})
		}

		// Optional: include raw RD coords too (nice for debugging)
		data = append(data,
			model.SimpleData{Name: "RD_X", Value: fmt.Sprintf("%.3f", pt.X)},
			model.SimpleData{Name: "RD_Y", Value: fmt.Sprintf("%.3f", pt.Y)},
		)

		pm := model.Placemark{
			Name: fmt.Sprintf("%s #%d", baseName, recNo),
			Point: &model.Point{
				Coordinates: fmt.Sprintf("%.8f,%.8f,0", lon, lat),
			},
			ExtendedData: &model.ExtendedData{
				Data: data,
			},
		}

		kml.Document.Placemark = append(kml.Document.Placemark, pm)
	}

	return kml, nil
}

func unzipNeeded(zipPath, dstDir, baseName string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()

	want := map[string]bool{
		baseName + ".shp": true,
		baseName + ".shx": true,
		baseName + ".dbf": true,
		baseName + ".prj": true, // optional but nice to keep
	}

	found := map[string]bool{}
	for _, f := range zr.File {
		name := filepath.Base(f.Name)
		if !want[name] {
			continue
		}

		rc, err := f.Open()
		if err != nil {
			return err
		}

		outPath := filepath.Join(dstDir, name)
		out, err := os.Create(outPath)
		if err != nil {
			rc.Close()
			return err
		}

		if _, err := io.Copy(out, rc); err != nil {
			out.Close()
			rc.Close()
			return err
		}

		out.Close()
		rc.Close()
		found[name] = true
	}

	// SHP requires at least shp+shx+dbf
	for _, req := range []string{baseName + ".shp", baseName + ".shx", baseName + ".dbf"} {
		if !found[req] {
			return fmt.Errorf("missing %s in zip (or failed to extract)", req)
		}
	}
	return nil
}

func normalizeDBFFieldName(s string) string {
	// go-shp's Field.String() can be like "FIELDNAME C(50)".
	// We'll keep the first token.
	s = strings.TrimSpace(s)
	if s == "" {
		return "FIELD"
	}
	parts := strings.Fields(s)
	return strings.TrimSpace(parts[0])
}

// RDToWGS84 converts Amersfoort / RD New (EPSG:28992) to WGS84 lon/lat.
// Common Dutch approximation; good enough for KML / map display.
func RDToWGS84(x, y float64) (lon, lat float64) {
	const x0 = 155000.0
	const y0 = 463000.0

	dx := (x - x0) * 1e-5
	dy := (y - y0) * 1e-5

	latSec := 52.15517440*3600 +
		3235.65389*dy +
		-32.58297*math.Pow(dx, 2) +
		-0.24750*math.Pow(dy, 2) +
		-0.84978*math.Pow(dx, 2)*dy +
		-0.06550*math.Pow(dy, 3) +
		-0.01709*math.Pow(dx, 2)*math.Pow(dy, 2) +
		-0.00738*dx +
		0.00530*math.Pow(dx, 4) +
		-0.00039*math.Pow(dx, 2)*math.Pow(dy, 3) +
		0.00033*math.Pow(dx, 4)*dy +
		-0.00012*dx*dy

	lonSec := 5.38720621*3600 +
		5260.52916*dx +
		105.94684*dx*dy +
		2.45656*dx*math.Pow(dy, 2) +
		-0.81885*math.Pow(dx, 3) +
		0.05594*dx*math.Pow(dy, 3) +
		-0.05607*math.Pow(dx, 3)*dy +
		0.01199*dy +
		-0.00256*math.Pow(dx, 3)*math.Pow(dy, 2) +
		0.00128*dx*math.Pow(dy, 4) +
		0.00022*math.Pow(dy, 2) +
		-0.00022*math.Pow(dx, 2) +
		0.00026*math.Pow(dx, 5)

	lat = latSec / 3600.0
	lon = lonSec / 3600.0
	return lon, lat
}

func DetectShapefileBaseNameInZip(zipPath string) (string, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return "", err
	}
	defer zr.Close()

	var base string
	for _, f := range zr.File {
		name := filepath.Base(f.Name)
		if strings.HasSuffix(strings.ToLower(name), ".shp") {
			b := strings.TrimSuffix(name, filepath.Ext(name))
			if base == "" {
				base = b
			} else if base != b {
				return "", fmt.Errorf("multiple .shp files in zip: %q and %q", base+".shp", b+".shp")
			}
		}
	}

	if base == "" {
		return "", fmt.Errorf("no .shp found in zip")
	}
	return base, nil
}
