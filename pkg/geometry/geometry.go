package geometry

import (
	"strconv"
	"strings"

	"app/pkg/model"
)

type Coordinate struct {
	Lat float64
	Lon float64
}

func CoordinateFromPlacemark(placemark model.Placemark) (Coordinate, bool) {
	if placemark.Point != nil {
		return coordinateFromPoint(placemark.Point)
	}

	if placemark.Polygon != nil {
		return coordinateFromPolygon(placemark.Polygon)
	}

	return Coordinate{}, false
}

func coordinateFromPoint(point *model.Point) (Coordinate, bool) {
	coordinates := strings.TrimSpace(point.Coordinates)
	if coordinates == "" {
		return Coordinate{}, false
	}

	parts := strings.Fields(coordinates)
	if len(parts) == 0 {
		return Coordinate{}, false
	}

	return parseKmlCoordinate(parts[0])
}

func coordinateFromPolygon(polygon *model.Polygon) (Coordinate, bool) {
	coordinates := strings.TrimSpace(
		polygon.OuterBoundaryIs.LinearRing.Coordinates,
	)

	if coordinates == "" {
		return Coordinate{}, false
	}

	parts := strings.Fields(coordinates)
	if len(parts) == 0 {
		return Coordinate{}, false
	}

	var totalLat float64
	var totalLon float64
	var count float64

	for _, part := range parts {
		coordinate, ok := parseKmlCoordinate(part)
		if !ok {
			continue
		}

		totalLat += coordinate.Lat
		totalLon += coordinate.Lon
		count++
	}

	if count == 0 {
		return Coordinate{}, false
	}

	return Coordinate{
		Lat: totalLat / count,
		Lon: totalLon / count,
	}, true
}

func parseKmlCoordinate(value string) (Coordinate, bool) {
	parts := strings.Split(strings.TrimSpace(value), ",")
	if len(parts) < 2 {
		return Coordinate{}, false
	}

	lon, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return Coordinate{}, false
	}

	lat, err := strconv.ParseFloat(parts[1], 64)
	if err != nil {
		return Coordinate{}, false
	}

	return Coordinate{
		Lat: lat,
		Lon: lon,
	}, true
}
